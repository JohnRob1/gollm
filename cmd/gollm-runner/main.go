// Command gollm-runner serves an interactive local Test Runner & Parameter Tuning
// Inspector for gollm with a Confidence-Barrier 3-Bar Graph and live
// transpiler execution.
//
// Usage:
//
//	gollm-runner [--addr 127.0.0.1:8787] [--report reports/dashboard.html]
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gollm/decision"
	"gollm/decision/choice"
	"gollm/decision/noul"
	"gollm/transpile"
)

//go:embed ui.html
var uiHTML string

//go:embed github_snippets.json
var githubSnippetsJSON []byte

type githubSnippet struct {
	StartLine int    `json:"start_line"`
	FocusLine int    `json:"focus_line"`
	Code      string `json:"code"`
}

var embeddedGitHubSnippets = func() map[string]githubSnippet {
	m := make(map[string]githubSnippet)
	_ = json.Unmarshal(githubSnippetsJSON, &m)
	return m
}()

const (
	defaultAddr          = "127.0.0.1:8787"
	defaultReportPath    = "reports/dashboard.html"
	defaultTier1Model    = "coba:1b"
	defaultTier2Model    = ""
	defaultTier3Model    = "qwen3:4b-instruct-2507-q4_K_M"
	defaultMinConfidence = 0.70
	defaultMinMargin     = 0.40
)

// DefaultBarriers defines the confidence barrier sweep X-axis steps in 0.05 intervals.
var DefaultBarriers = []float64{0.30, 0.35, 0.40, 0.45, 0.50, 0.55, 0.60, 0.65, 0.70, 0.75, 0.80, 0.85, 0.90}

// Report mirrors the dashboard telemetry JSON schema with Tier 3 and
// confidence-barrier sweep extensions.
type Report struct {
	GeneratedAt    string                  `json:"generated_at"`
	Tier1Model     string                  `json:"tier1_model"`
	Tier2Model     string                  `json:"tier2_model"`
	Tier3Model     string                  `json:"tier3_model,omitempty"`
	EnableTier2    bool                    `json:"enable_tier2"`
	EnableTier3    bool                    `json:"enable_tier3"`
	DisableContext bool                    `json:"disable_context"`
	MinConfidence  float64                 `json:"min_confidence"`
	MinMargin      float64                 `json:"min_margin"`
	GoplsReady     bool                    `json:"gopls_ready"`
	GoplsInitMs    float64                 `json:"gopls_init_ms"`
	TotalCases     int                     `json:"total_cases"`
	PassedT1       int                     `json:"passed_t1"`
	PassedT2       int                     `json:"passed_t2"`
	PassedT3       int                     `json:"passed_t3,omitempty"`
	FailClosed     int                     `json:"fail_closed"`
	Wrong          int                     `json:"wrong"`
	TotalTimeMs    float64                 `json:"total_time_ms"`
	Tier1TimeMs    float64                 `json:"tier1_time_ms"`
	Tier2TimeMs    float64                 `json:"tier2_time_ms"`
	Tier3TimeMs    float64                 `json:"tier3_time_ms,omitempty"`
	BarrierSweep   []BarrierPoint          `json:"barrier_sweep"`
	BarrierStats   map[string]BarrierStats `json:"barrier_stats,omitempty"`
	Cases          []Case                  `json:"cases"`
}

// BarrierStats stores measured counts and latencies for a single confidence barrier.
type BarrierStats struct {
	Barrier     float64 `json:"barrier"`
	PassedT1    int     `json:"passed_t1"`
	PassedT2    int     `json:"passed_t2"`
	PassedT3    int     `json:"passed_t3,omitempty"`
	FailClosed  int     `json:"fail_closed"`
	Wrong       int     `json:"wrong"`
	Tier1TimeMs float64 `json:"tier1_time_ms"`
	Tier2TimeMs float64 `json:"tier2_time_ms"`
	TotalTimeMs float64 `json:"total_time_ms"`
}

// Case holds a single transpilation test case, its emitted output, and its
// per-tier traces.
type Case struct {
	ID              int               `json:"id"`
	Repo            string            `json:"repo"`
	Source          string            `json:"source"`
	SourceURL       string            `json:"source_url,omitempty"`
	Name            string            `json:"name"`
	Status          string            `json:"status"` // "PASS_T1", "PASS_T2", "PASS_T3", "FAIL_CLOSED", "WRONG"
	InputCode       string            `json:"input_code"`
	OutputCode      string            `json:"output_code"`
	ErrorText       string            `json:"error_text,omitempty"`
	Tier1Ms         float64           `json:"tier1_ms"`
	Tier2Ms         float64           `json:"tier2_ms"`
	Tier3Ms         float64           `json:"tier3_ms,omitempty"`
	TotalMs         float64           `json:"total_ms"`
	LSPDocs         map[string]string `json:"lsp_docs"`
	Tier1Traces     []transpile.Trace `json:"tier1_traces"`
	Tier2Traces     []transpile.Trace `json:"tier2_traces"`
	Tier3Traces     []transpile.Trace `json:"tier3_traces,omitempty"`
	WantSubs        []string          `json:"want_subs,omitempty"`
	GitHubSnippet   string            `json:"github_snippet,omitempty"`
	GitHubStartLine int               `json:"github_start_line,omitempty"`
	GitHubFocusLine int               `json:"github_focus_line,omitempty"`

	origStatus     string
	origSelections map[string]string
}

// BarrierPoint summarizes Passed / Fail-Closed / Failed counts at a single
// confidence barrier B.
type BarrierPoint struct {
	Barrier    float64 `json:"barrier"`
	Passed     int     `json:"passed"`
	FailClosed int     `json:"fail_closed"`
	Failed     int     `json:"failed"`
	Total      int     `json:"total"`
	IsCurrent  bool    `json:"is_current,omitempty"`
}

// RunRequest tunes transpiler options and triggers live execution via POST /api/run.
type RunRequest struct {
	CaseIDs        []int     `json:"case_ids,omitempty"`
	MinConfidence  float64   `json:"min_confidence"`
	MinMargin      *float64  `json:"min_margin,omitempty"`
	Tier1Model     string    `json:"tier1_model"`
	Tier2Model     string    `json:"tier2_model"`
	EnableTier2    *bool     `json:"enable_tier2,omitempty"`
	Tier3Model     string    `json:"tier3_model"`
	EnableTier3    bool      `json:"enable_tier3"`
	DisableContext bool      `json:"disable_context"`
	RunSweep       bool      `json:"run_sweep,omitempty"`
	Barriers       []float64 `json:"barriers,omitempty"`
}

// RunCaseFunc executes a single Case with tuned transpile.Options.
type RunCaseFunc func(ctx context.Context, c Case, opts transpile.Options) Case

// RunStatus reports live execution progress and cleanup readiness via GET /api/status.
type RunStatus struct {
	State          string `json:"state"` // "ready", "running", "cleaning"
	Phase          string `json:"phase,omitempty"`
	Done           int    `json:"done,omitempty"`
	Total          int    `json:"total,omitempty"`
	Message        string `json:"message"`
	ReadyForNewRun bool   `json:"ready_for_new_run"`
}

// Server exposes the test runner UI and JSON API endpoints.
type Server struct {
	mu          sync.RWMutex
	runMu       sync.Mutex
	statusMu    sync.Mutex
	status      RunStatus
	cancelFn    context.CancelFunc
	report      Report
	defaultOpts transpile.Options
	runCase     RunCaseFunc
}

// NewServer builds a Server initialized with the provided Report.
// Custom deciders/generators in opts (such as mocks in tests) are preserved
// across POST /api/run requests.
func NewServer(rep Report, opts transpile.Options, runCase RunCaseFunc) *Server {
	normalizeReport(&rep)
	return &Server{
		report:      rep,
		defaultOpts: opts,
		runCase:     runCase,
		status: RunStatus{
			State:          "ready",
			Message:        "Ready to run a new test",
			ReadyForNewRun: true,
		},
	}
}

func (s *Server) setStatus(st RunStatus) {
	s.statusMu.Lock()
	s.status = st
	s.statusMu.Unlock()
}

func (s *Server) getStatus() RunStatus {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()
	return s.status
}

// Handler returns the HTTP router for GET /, GET /api/report, GET /api/status,
// POST /api/run, and POST /api/cancel with permissive local CORS headers.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /api/report", s.handleGetReport)
	mux.HandleFunc("GET /api/status", s.handleGetStatus)
	mux.HandleFunc("POST /api/run", s.handlePostRun)
	mux.HandleFunc("POST /api/cancel", s.handlePostCancel)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) handleGetStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.getStatus())
}

func (s *Server) handlePostCancel(w http.ResponseWriter, _ *http.Request) {
	s.statusMu.Lock()
	fn := s.cancelFn
	if fn != nil {
		s.status = RunStatus{
			State:          "cleaning",
			Message:        "Canceling run and cleaning up models...",
			ReadyForNewRun: false,
		}
	}
	s.statusMu.Unlock()
	if fn != nil {
		fn()
	}
	writeJSON(w, http.StatusOK, s.getStatus())
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = io.WriteString(w, uiHTML)
}

func (s *Server) handleGetReport(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	rep := cloneReport(s.report)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handlePostRun(w http.ResponseWriter, r *http.Request) {
	var req RunRequest
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid JSON request: %v", err)})
		return
	}

	s.runMu.Lock()
	defer s.runMu.Unlock()

	s.mu.RLock()
	cur := cloneReport(s.report)
	s.mu.RUnlock()

	tier1Model := strings.TrimSpace(req.Tier1Model)
	if tier1Model == "" {
		tier1Model = cur.Tier1Model
	}
	if tier1Model == "" {
		tier1Model = defaultTier1Model
	}

	enableTier2 := cur.EnableTier2
	if req.EnableTier2 != nil {
		enableTier2 = *req.EnableTier2
	}
	tier2Model := strings.TrimSpace(req.Tier2Model)
	if tier2Model == "" && enableTier2 {
		tier2Model = cur.Tier2Model
	}
	if tier2Model == "" && enableTier2 {
		tier2Model = defaultTier2Model
	}

	enableTier3 := req.EnableTier3
	tier3Model := strings.TrimSpace(req.Tier3Model)
	if enableTier3 && tier3Model == "" {
		tier3Model = cur.Tier3Model
	}
	if enableTier3 && tier3Model == "" {
		tier3Model = defaultTier3Model
	}

	minConf := req.MinConfidence
	if minConf <= 0 {
		if cur.MinConfidence > 0 {
			minConf = cur.MinConfidence
		} else {
			minConf = defaultMinConfidence
		}
	}
	minMargin := cur.MinMargin
	if req.MinMargin != nil {
		minMargin = *req.MinMargin
	} else if minMargin < 0 {
		minMargin = defaultMinMargin
	}

	opts := s.buildTranspileOptions(tier1Model, tier2Model, enableTier2, tier3Model, enableTier3, minConf, minMargin, req.DisableContext)

	targetSet := make(map[int]bool, len(req.CaseIDs))
	for _, id := range req.CaseIDs {
		targetSet[id] = true
	}

	runCtx, runCancel := context.WithTimeout(r.Context(), 3*time.Minute)
	s.statusMu.Lock()
	s.cancelFn = runCancel
	s.status = RunStatus{
		State:          "running",
		Phase:          "Tier 1",
		Message:        "Starting Tier 1...",
		ReadyForNewRun: false,
	}
	s.statusMu.Unlock()

	isRealLocal := opts.Decider == nil && opts.FallbackDecider == nil && opts.Tier3Generator == nil
	defer func() {
		wasCanceled := errors.Is(runCtx.Err(), context.Canceled)
		runCancel()
		s.statusMu.Lock()
		s.cancelFn = nil
		s.statusMu.Unlock()
		if isRealLocal {
			s.setStatus(RunStatus{
				State:          "cleaning",
				Message:        "Cleaning up GPU models...",
				ReadyForNewRun: false,
			})
			cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 6*time.Second)
			if tier2Model != "" {
				unloadLocalModel(cleanCtx, "ollaya", tier2Model)
			}
			if tier3Model != "" {
				unloadLocalModel(cleanCtx, "ollama", tier3Model)
			}
			cleanCancel()
		}
		if wasCanceled {
			s.setStatus(RunStatus{
				State:          "ready",
				Message:        "Canceled and cleaned up — ready to run a new test",
				ReadyForNewRun: true,
			})
		} else {
			s.setStatus(RunStatus{
				State:          "ready",
				Message:        "Cleaned up — ready to run a new test",
				ReadyForNewRun: true,
			})
		}
	}()

	updatedCases := make([]Case, len(cur.Cases))
	copy(updatedCases, cur.Cases)

	memoDecider := newMemoDecider()
	if s.runCase != nil {
		for i, c := range updatedCases {
			if runCtx.Err() != nil {
				break
			}
			if len(targetSet) > 0 && !targetSet[c.ID] {
				continue
			}
			updatedCases[i] = s.runCase(runCtx, c, opts)
			updatedCases[i].origStatus = c.origStatus
			updatedCases[i].origSelections = c.origSelections
			if len(updatedCases[i].WantSubs) == 0 && len(c.WantSubs) > 0 {
				updatedCases[i].WantSubs = c.WantSubs
			}
		}
	} else {
		executeBatch(runCtx, updatedCases, targetSet, opts, memoDecider, func(phase string, done, total int, msg string) {
			s.setStatus(RunStatus{
				State:          "running",
				Phase:          phase,
				Done:           done,
				Total:          total,
				Message:        msg,
				ReadyForNewRun: false,
			})
		})
	}

	if errors.Is(runCtx.Err(), context.Canceled) {
		writeJSON(w, http.StatusOK, map[string]any{"canceled": true})
		return
	}

	ctx := runCtx

	next := Report{
		GeneratedAt:    time.Now().Format("2006-01-02 15:04:05 MST"),
		Tier1Model:     tier1Model,
		Tier2Model:     tier2Model,
		Tier3Model:     tier3Model,
		EnableTier2:    enableTier2,
		EnableTier3:    enableTier3,
		DisableContext: req.DisableContext,
		MinConfidence:  minConf,
		MinMargin:      minMargin,
		GoplsReady:     cur.GoplsReady,
		GoplsInitMs:    cur.GoplsInitMs,
		BarrierStats:   maps.Clone(cur.BarrierStats),
		Cases:          updatedCases,
	}
	if next.BarrierStats == nil {
		next.BarrierStats = make(map[string]BarrierStats)
	}
	recomputeSummary(&next)
	if len(req.CaseIDs) == 0 {
		next.BarrierStats[barrierKey(minConf)] = barrierStatsFromReport(minConf, next)
	}

	if req.RunSweep {
		next.BarrierSweep = s.runRealBarrierSweep(ctx, updatedCases, opts, req.Barriers, minConf, next.BarrierStats)
	} else {
		next.BarrierSweep = ComputeBarrierSweep(updatedCases, req.Barriers, minConf, minMargin)
		applyBarrierStatsToSweep(next.BarrierSweep, next.BarrierStats)
	}

	s.mu.Lock()
	s.report = cloneReport(next)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, next)
}

func (s *Server) buildTranspileOptions(
	tier1Model, tier2Model string, enableTier2 bool,
	tier3Model string, enableTier3 bool,
	minConf, minMargin float64, disableContext bool,
) transpile.Options {
	opts := s.defaultOpts
	opts.Model = tier1Model
	opts.MinConfidence = decision.Probability(minConf)
	// transpileFileInternal treats MinMargin == 0 as "use default 0.40".
	// Use a tiny positive floor when the user explicitly tunes MinMargin to 0.0.
	if minMargin <= 0 {
		opts.MinMargin = decision.Probability(1e-9)
	} else {
		opts.MinMargin = decision.Probability(minMargin)
	}
	opts.DisableContext = disableContext

	if enableTier2 && tier2Model != "" {
		opts.NoFallback = false
		opts.FallbackModel = tier2Model
	} else {
		opts.NoFallback = true
		opts.FallbackModel = ""
		opts.FallbackDecider = nil
	}

	if enableTier3 && tier3Model != "" {
		opts.Tier3Model = tier3Model
	} else {
		opts.Tier3Model = ""
		opts.Tier3Generator = nil
	}
	return opts
}

func warmupLocalModel(ctx context.Context, model string) {
	if model == "" {
		return
	}
	prev, had := os.LookupEnv("GOLLM_HTTP_MODEL")
	_ = os.Setenv("GOLLM_HTTP_MODEL", model)
	defer func() {
		if had {
			_ = os.Setenv("GOLLM_HTTP_MODEL", prev)
		} else {
			_ = os.Unsetenv("GOLLM_HTTP_MODEL")
		}
	}()
	_, _ = noul.Noul(ctx, "warmup", "warmup")
}

func barrierKey(b float64) string {
	return fmt.Sprintf("%.2f", b)
}

func barrierStatsFromReport(b float64, rep Report) BarrierStats {
	return BarrierStats{
		Barrier:     b,
		PassedT1:    rep.PassedT1,
		PassedT2:    rep.PassedT2,
		PassedT3:    rep.PassedT3,
		FailClosed:  rep.FailClosed,
		Wrong:       rep.Wrong,
		Tier1TimeMs: rep.Tier1TimeMs,
		Tier2TimeMs: rep.Tier2TimeMs,
		TotalTimeMs: rep.TotalTimeMs,
	}
}

func applyBarrierStatsToSweep(points []BarrierPoint, stats map[string]BarrierStats) {
	for i := range points {
		if bs, ok := stats[barrierKey(points[i].Barrier)]; ok {
			points[i].Passed = bs.PassedT1 + bs.PassedT2 + bs.PassedT3
			points[i].FailClosed = bs.FailClosed
			points[i].Failed = bs.Wrong
		}
	}
}

func (s *Server) runRealBarrierSweep(
	ctx context.Context,
	cases []Case,
	baseOpts transpile.Options,
	customBarriers []float64,
	activeBarrier float64,
	statsOut map[string]BarrierStats,
) []BarrierPoint {
	barriers := buildBarrierList(customBarriers, activeBarrier)
	points := make([]BarrierPoint, len(barriers))
	for bi, b := range barriers {
		if ctx.Err() != nil {
			break
		}
		bKey := barrierKey(b)
		if math.Abs(b-activeBarrier) < 1e-4 && statsOut != nil {
			if bs, ok := statsOut[bKey]; ok {
				points[bi] = BarrierPoint{
					Barrier:    b,
					Passed:     bs.PassedT1 + bs.PassedT2 + bs.PassedT3,
					FailClosed: bs.FailClosed,
					Failed:     bs.Wrong,
					Total:      len(cases),
					IsCurrent:  true,
				}
				continue
			}
		}

		s.setStatus(RunStatus{
			State:          "running",
			Phase:          "Sweep",
			Done:           bi + 1,
			Total:          len(barriers),
			Message:        fmt.Sprintf("Sweep %d/%d (barrier %.2f)", bi+1, len(barriers), b),
			ReadyForNewRun: false,
		})

		bOpts := baseOpts
		bOpts.MinConfidence = decision.Probability(b)

		bCases := make([]Case, len(cases))
		copy(bCases, cases)
		if s.runCase != nil {
			for i, c := range bCases {
				if ctx.Err() != nil {
					break
				}
				bCases[i] = s.runCase(ctx, c, bOpts)
			}
		} else {
			executeBatch(ctx, bCases, nil, bOpts, nil, nil)
		}
		if ctx.Err() != nil {
			break
		}

		var passed, failClosed, failed int
		var passedT1, passedT2, passedT3 int
		var t1Ms, t2Ms, totalMs float64
		for _, res := range bCases {
			t1Ms += res.Tier1Ms
			t2Ms += res.Tier2Ms
			totalMs += res.TotalMs
			switch res.Status {
			case "PASS_T1":
				passed++
				passedT1++
			case "PASS_T2":
				passed++
				passedT2++
			case "PASS_T3":
				passed++
				passedT3++
			case "WRONG":
				failed++
			default:
				failClosed++
			}
		}
		if statsOut != nil {
			statsOut[bKey] = BarrierStats{
				Barrier:     b,
				PassedT1:    passedT1,
				PassedT2:    passedT2,
				PassedT3:    passedT3,
				FailClosed:  failClosed,
				Wrong:       failed,
				Tier1TimeMs: t1Ms,
				Tier2TimeMs: t2Ms,
				TotalTimeMs: totalMs,
			}
		}
		points[bi] = BarrierPoint{
			Barrier:    b,
			Passed:     passed,
			FailClosed: failClosed,
			Failed:     failed,
			Total:      len(cases),
			IsCurrent:  math.Abs(b-activeBarrier) < 1e-4,
		}
	}
	return points
}

// executeBatch runs target cases in strict batched passes so Tier 2 (Ollaya)
// and Tier 3 (Ollama) never compete for GPU VRAM:
//   - Pass 1: Tier 1 across all target cases
//   - Pass 2: Unload Tier 3 (if real local), run Tier 2 ONLY on deferred cases
//   - Pass 3: Unload Tier 2 (if real local), run Tier 3 ONLY on fail-closed cases
//     using a pre-resolved stub decider so Tier 2 is never reloaded during Pass 3.
func executeBatch(ctx context.Context, cases []Case, targetSet map[int]bool, opts transpile.Options, memo *memoDecider, progress func(phase string, done, total int, msg string)) {
	type pendingCase struct {
		idx      int
		orig     Case
		lf       *transpile.Lockfile
		filename string
		lastErr  error
	}

	var targets []*pendingCase
	for i := range cases {
		if len(targetSet) > 0 && !targetSet[cases[i].ID] {
			continue
		}
		orig := cases[i]
		out := orig
		out.ErrorText = ""
		out.OutputCode = ""
		out.Tier1Ms = 0
		out.Tier2Ms = 0
		out.Tier3Ms = 0
		out.TotalMs = 0
		out.Tier1Traces = nil
		out.Tier2Traces = nil
		out.Tier3Traces = nil
		out.LSPDocs = make(map[string]string)
		cases[i] = out
		targets = append(targets, &pendingCase{
			idx:      i,
			orig:     orig,
			lf:       transpile.NewLockfile(),
			filename: fmt.Sprintf("case_%d.go", orig.ID),
		})
	}
	if len(targets) == 0 {
		return
	}

	isRealLocal := opts.Decider == nil && opts.FallbackDecider == nil && opts.Tier3Generator == nil
	tier2Enabled := !opts.NoFallback && (opts.FallbackModel != "" || opts.FallbackDecider != nil)
	tier3Enabled := opts.Tier3Generator != nil || strings.TrimSpace(opts.Tier3Model) != ""
	totalPasses := 1
	if tier2Enabled {
		totalPasses++
	}
	if tier3Enabled {
		totalPasses++
	}

	t1Decider := opts.Decider
	if t1Decider == nil {
		t1Decider = systemOneModelDecider{model: opts.Model}
	}
	if memo != nil {
		t1Decider = memo.wrap(opts.Model, t1Decider)
	}

	// Pass 1: Tier 1 across all target cases.
	if isRealLocal && opts.Model != "" {
		warmupLocalModel(ctx, opts.Model)
	}
	var needTier2 []*pendingCase
	var needTier3 []*pendingCase
	for idx, p := range targets {
		if ctx.Err() != nil {
			return
		}
		if progress != nil && (idx%5 == 0 || idx == len(targets)-1) {
			progress("Tier 1", idx+1, len(targets), fmt.Sprintf("Pass 1/%d (Tier 1): %d/%d tests", totalPasses, idx+1, len(targets)))
		}
		c := &cases[p.idx]
		t1Opts := transpile.Options{
			Decider:        t1Decider,
			Lockfile:       p.lf,
			MinConfidence:  opts.MinConfidence,
			MinMargin:      opts.MinMargin,
			MaxDepth:       opts.MaxDepth,
			Model:          opts.Model,
			NoFallback:     true,
			DisableContext: opts.DisableContext,
			UseGopls:       opts.UseGopls,
		}
		t1Start := time.Now()
		res1, err1 := transpile.File(ctx, p.filename, []byte(c.InputCode), t1Opts)
		c.Tier1Ms = float64(time.Since(t1Start).Microseconds()) / 1000.0
		if res1 != nil {
			c.Tier1Traces = res1.Traces
			mergeLSPDocs(c.LSPDocs, res1.Traces)
		}
		if err1 == nil && res1 != nil {
			c.OutputCode = string(res1.GoSource)
			c.TotalMs = c.Tier1Ms
			if verifyCaseOutput(*c, c.OutputCode) {
				c.Status = "PASS_T1"
			} else {
				c.Status = "WRONG"
			}
			continue
		}
		p.lastErr = err1
		if tier2Enabled && shouldEscalate(err1, res1) {
			needTier2 = append(needTier2, p)
		} else if tier3Enabled && p.lastErr != nil {
			needTier3 = append(needTier3, p)
		} else {
			finalizeFailClosed(c, p.lastErr)
		}
	}

	// Pass 2: Tier 2 ONLY for deferred cases.
	t2Model := opts.FallbackModel
	if t2Model == "" {
		t2Model = defaultTier2Model
	}
	if len(needTier2) > 0 {
		// Free Ollama Tier 3 VRAM before loading Tier 2 so Tier 2 stays 100% on GPU.
		if isRealLocal && strings.TrimSpace(opts.Tier3Model) != "" {
			unloadLocalModel(ctx, "ollama", opts.Tier3Model)
		}

		t2Decider := opts.FallbackDecider
		if t2Decider == nil && opts.Decider != nil {
			t2Decider = opts.Decider
		}
		if t2Decider == nil {
			t2Decider = systemOneModelDecider{model: t2Model}
		}
		if memo != nil {
			t2Decider = memo.wrap(t2Model, t2Decider)
		}
		// Warm up Tier 2 once in VRAM before starting per-case inference timers so
		// cold model loading does not spike the first barrier.
		if isRealLocal && t2Model != "" {
			if progress != nil {
				progress("Tier 2", 0, len(needTier2), fmt.Sprintf("Loading %s into VRAM...", t2Model))
			}
			warmupLocalModel(ctx, t2Model)
		}

		for idx, p := range needTier2 {
			if ctx.Err() != nil {
				return
			}
			if progress != nil {
				progress("Tier 2", idx+1, len(needTier2), fmt.Sprintf("Pass 2/%d (Tier 2): %d/%d escalated", totalPasses, idx+1, len(needTier2)))
			}
			c := &cases[p.idx]
			t2Opts := transpile.Options{
				Decider:        t2Decider,
				Lockfile:       p.lf,
				MinConfidence:  opts.MinConfidence,
				MinMargin:      opts.MinMargin,
				MaxDepth:       opts.MaxDepth,
				Model:          t2Model,
				NoFallback:     true,
				DisableContext: opts.DisableContext,
				UseGopls:       opts.UseGopls,
			}
			t2Start := time.Now()
			res2, err2 := transpile.File(ctx, p.filename, []byte(c.InputCode), t2Opts)
			c.Tier2Ms = float64(time.Since(t2Start).Microseconds()) / 1000.0
			if res2 != nil {
				c.Tier2Traces = res2.Traces
				mergeLSPDocs(c.LSPDocs, res2.Traces)
			}
			if err2 == nil && res2 != nil {
				c.OutputCode = string(res2.GoSource)
				c.TotalMs = c.Tier1Ms + c.Tier2Ms
				if verifyCaseOutput(*c, c.OutputCode) {
					c.Status = "PASS_T2"
				} else {
					c.Status = "WRONG"
				}
				continue
			}
			p.lastErr = err2
			if tier3Enabled && p.lastErr != nil {
				needTier3 = append(needTier3, p)
			} else {
				finalizeFailClosed(c, p.lastErr)
			}
		}
	}

	// Pass 3: Tier 3 ONLY for remaining fail-closed cases.
	if len(needTier3) > 0 {
		// Unload Tier 2 from Ollaya before Pass 3 so Tier 3 runs 100% on GPU!
		if isRealLocal && t2Model != "" {
			unloadLocalModel(ctx, "ollaya", t2Model)
		}

		for idx, p := range needTier3 {
			if ctx.Err() != nil {
				return
			}
			if progress != nil {
				progress("Tier 3", idx+1, len(needTier3), fmt.Sprintf("Pass %d/%d (Tier 3): %d/%d fail-closed", totalPasses, totalPasses, idx+1, len(needTier3)))
			}
			c := &cases[p.idx]
			t3Opts := transpile.Options{
				Decider:        preResolvedFailClosedDecider{err: p.lastErr},
				Lockfile:       p.lf,
				MinConfidence:  opts.MinConfidence,
				MinMargin:      opts.MinMargin,
				MaxDepth:       opts.MaxDepth,
				Model:          opts.Model,
				NoFallback:     true,
				DisableContext: opts.DisableContext,
				UseGopls:       opts.UseGopls,
				Tier3Model:     opts.Tier3Model,
				Tier3Generator: opts.Tier3Generator,
				Tier3Endpoint:  opts.Tier3Endpoint,
			}
			t3Start := time.Now()
			res3, err3 := transpile.File(ctx, p.filename, []byte(c.InputCode), t3Opts)
			wallT3Ms := float64(time.Since(t3Start).Microseconds()) / 1000.0

			if res3 != nil {
				var t3Only []transpile.Trace
				for _, tr := range res3.Traces {
					if tr.Method == "tier3" {
						t3Only = append(t3Only, tr)
					}
				}
				c.Tier3Traces = t3Only
				if len(t3Only) > 0 && t3Only[0].DurationMs > 0 {
					c.Tier3Ms = t3Only[0].DurationMs
				} else {
					c.Tier3Ms = wallT3Ms
				}
			}

			if err3 == nil && res3 != nil {
				c.OutputCode = string(res3.GoSource)
				c.TotalMs = c.Tier1Ms + c.Tier2Ms + c.Tier3Ms
				if verifyCaseOutput(*c, c.OutputCode) {
					c.Status = "PASS_T3"
				} else {
					c.Status = "WRONG"
				}
				continue
			}
			finalizeFailClosed(c, err3)
		}
	}

	// Preserve baseline metadata across runs.
	for _, p := range targets {
		cases[p.idx].origStatus = p.orig.origStatus
		cases[p.idx].origSelections = p.orig.origSelections
		if len(cases[p.idx].WantSubs) == 0 && len(p.orig.WantSubs) > 0 {
			cases[p.idx].WantSubs = p.orig.WantSubs
		}
	}
}

func finalizeFailClosed(c *Case, err error) {
	if err != nil {
		c.ErrorText = err.Error()
	}
	c.Status = "FAIL_CLOSED"
	c.TotalMs = c.Tier1Ms + c.Tier2Ms + c.Tier3Ms
}

// preResolvedFailClosedDecider short-circuits unresolved fields during Pass 3
// without touching Tier 1/Tier 2 models so Tier 2 is never reloaded into VRAM.
type preResolvedFailClosedDecider struct {
	err error
}

func (d preResolvedFailClosedDecider) Choice(_ context.Context, _, _ string, _ ...decision.Option) (decision.ChoiceResult, error) {
	if d.err != nil {
		return decision.ChoiceResult{}, d.err
	}
	return decision.ChoiceResult{}, errors.New("ambiguous projection: escalated to tier 3")
}

// unloadLocalModel stops a model in ollaya or ollama (best-effort) to free GPU
// VRAM before loading the next tier's model.
func unloadLocalModel(ctx context.Context, binary, model string) {
	model = strings.TrimSpace(model)
	if model == "" {
		return
	}
	binPath, err := exec.LookPath(binary)
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return
		}
		candidate := filepath.Join(home, ".local", "bin", binary)
		if _, serr := os.Stat(candidate); serr != nil {
			return
		}
		binPath = candidate
	}
	uCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(uCtx, binPath, "stop", model)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("unload %s %s: %v (%s)", binary, model, err, strings.TrimSpace(string(out)))
	} else {
		log.Printf("unloaded %s model %s to free VRAM", binary, model)
	}
}

// executeCase runs a 3-tier transpilation pass (Tier 1 -> Tier 2 -> Tier 3) via
// transpile.File while collecting exact per-tier timings and traces.
func executeCase(ctx context.Context, c Case, opts transpile.Options, memo *memoDecider) Case {
	out := c
	out.ErrorText = ""
	out.OutputCode = ""
	out.Tier1Ms = 0
	out.Tier2Ms = 0
	out.Tier3Ms = 0
	out.TotalMs = 0
	out.Tier1Traces = nil
	out.Tier2Traces = nil
	out.Tier3Traces = nil
	out.LSPDocs = make(map[string]string)

	lf := transpile.NewLockfile()
	filename := fmt.Sprintf("case_%d.go", c.ID)

	t1Decider := opts.Decider
	if t1Decider == nil {
		t1Decider = systemOneModelDecider{model: opts.Model}
	}
	if memo != nil {
		t1Decider = memo.wrap(opts.Model, t1Decider)
	}

	// Pass 1: Tier 1
	t1Opts := transpile.Options{
		Decider:        t1Decider,
		Lockfile:       lf,
		MinConfidence:  opts.MinConfidence,
		MinMargin:      opts.MinMargin,
		MaxDepth:       opts.MaxDepth,
		Model:          opts.Model,
		NoFallback:     true,
		DisableContext: opts.DisableContext,
		UseGopls:       opts.UseGopls,
	}
	t1Start := time.Now()
	res1, err1 := transpile.File(ctx, filename, []byte(c.InputCode), t1Opts)
	out.Tier1Ms = float64(time.Since(t1Start).Microseconds()) / 1000.0
	if res1 != nil {
		out.Tier1Traces = res1.Traces
		mergeLSPDocs(out.LSPDocs, res1.Traces)
	}
	if err1 == nil && res1 != nil {
		out.OutputCode = string(res1.GoSource)
		out.TotalMs = out.Tier1Ms
		if verifyCaseOutput(out, out.OutputCode) {
			out.Status = "PASS_T1"
		} else {
			out.Status = "WRONG"
		}
		return out
	}

	lastErr := err1
	lastOpts := t1Opts

	// Pass 2: Tier 2 (if enabled and Tier 1 failed closed on ambiguity/model error)
	tier2Enabled := !opts.NoFallback && (opts.FallbackModel != "" || opts.FallbackDecider != nil)
	if tier2Enabled && shouldEscalate(err1, res1) {
		t2Decider := opts.FallbackDecider
		if t2Decider == nil && opts.Decider != nil {
			t2Decider = opts.Decider
		}
		t2Model := opts.FallbackModel
		if t2Model == "" {
			t2Model = defaultTier2Model
		}
		if t2Decider == nil {
			t2Decider = systemOneModelDecider{model: t2Model}
		}
		if memo != nil {
			t2Decider = memo.wrap(t2Model, t2Decider)
		}

		t2Opts := transpile.Options{
			Decider:        t2Decider,
			Lockfile:       lf,
			MinConfidence:  opts.MinConfidence,
			MinMargin:      opts.MinMargin,
			MaxDepth:       opts.MaxDepth,
			Model:          t2Model,
			NoFallback:     true,
			DisableContext: opts.DisableContext,
			UseGopls:       opts.UseGopls,
		}
		t2Start := time.Now()
		res2, err2 := transpile.File(ctx, filename, []byte(c.InputCode), t2Opts)
		out.Tier2Ms = float64(time.Since(t2Start).Microseconds()) / 1000.0
		if res2 != nil {
			out.Tier2Traces = res2.Traces
			mergeLSPDocs(out.LSPDocs, res2.Traces)
		}
		if err2 == nil && res2 != nil {
			out.OutputCode = string(res2.GoSource)
			out.TotalMs = out.Tier1Ms + out.Tier2Ms
			if verifyCaseOutput(out, out.OutputCode) {
				out.Status = "PASS_T2"
			} else {
				out.Status = "WRONG"
			}
			return out
		}
		lastErr = err2
		lastOpts = t2Opts
	}

	// Pass 3: Tier 3 code-gen fallback (if enabled)
	tier3Enabled := opts.Tier3Generator != nil || strings.TrimSpace(opts.Tier3Model) != ""
	if tier3Enabled && lastErr != nil {
		t3Opts := lastOpts
		t3Opts.Tier3Model = opts.Tier3Model
		t3Opts.Tier3Generator = opts.Tier3Generator
		t3Opts.Tier3Endpoint = opts.Tier3Endpoint

		t3Start := time.Now()
		res3, err3 := transpile.File(ctx, filename, []byte(c.InputCode), t3Opts)
		wallT3Ms := float64(time.Since(t3Start).Microseconds()) / 1000.0

		if res3 != nil {
			var t3Only []transpile.Trace
			for _, tr := range res3.Traces {
				if tr.Method == "tier3" {
					t3Only = append(t3Only, tr)
				}
			}
			out.Tier3Traces = t3Only
			if len(t3Only) > 0 && t3Only[0].DurationMs > 0 {
				out.Tier3Ms = t3Only[0].DurationMs
			} else {
				out.Tier3Ms = wallT3Ms
			}
		}

		if err3 == nil && res3 != nil {
			out.OutputCode = string(res3.GoSource)
			out.TotalMs = out.Tier1Ms + out.Tier2Ms + out.Tier3Ms
			if verifyCaseOutput(out, out.OutputCode) {
				out.Status = "PASS_T3"
			} else {
				out.Status = "WRONG"
			}
			return out
		}
		lastErr = err3
	}

	if lastErr != nil {
		out.ErrorText = lastErr.Error()
	}
	out.Status = "FAIL_CLOSED"
	out.TotalMs = out.Tier1Ms + out.Tier2Ms + out.Tier3Ms
	return out
}

func shouldEscalate(err error, res *transpile.Result) bool {
	if err == nil {
		return false
	}
	if res != nil {
		for _, tr := range res.Traces {
			if tr.Method == "rejected" || tr.Method == "deferred" {
				return true
			}
		}
	}
	msg := err.Error()
	return strings.Contains(msg, "ambiguous projection") || strings.Contains(msg, "model call failed") || strings.Contains(msg, "reverse model call failed")
}

func verifyCaseOutput(c Case, outputCode string) bool {
	if len(c.WantSubs) > 0 {
		return verifyWantSubsAST(outputCode, c.WantSubs)
	}
	// When loaded from a report without explicit want_subs, preserve exact
	// verification against the baseline passing model selections.
	if len(c.origSelections) > 0 && !strings.Contains(outputCode, "gollm:tier3-review") {
		for _, tr := range c.Tier1Traces {
			if tr.Method == "model" {
				if want, ok := c.origSelections[tr.Dest]; ok && tr.Selected != want {
					return false
				}
			}
		}
		for _, tr := range c.Tier2Traces {
			if tr.Method == "model" {
				if want, ok := c.origSelections[tr.Dest]; ok && tr.Selected != want {
					return false
				}
			}
		}
	}
	return true
}

// systemOneModelDecider invokes decision.Choice with GOLLM_HTTP_MODEL pinned
// to the user's configured model for this tier (serialized under Server.runMu).
type systemOneModelDecider struct {
	model string
}

func (d systemOneModelDecider) Choice(ctx context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error) {
	if d.model != "" {
		prev, had := os.LookupEnv("GOLLM_HTTP_MODEL")
		_ = os.Setenv("GOLLM_HTTP_MODEL", d.model)
		defer func() {
			if had {
				_ = os.Setenv("GOLLM_HTTP_MODEL", prev)
			} else {
				_ = os.Unsetenv("GOLLM_HTTP_MODEL")
			}
		}()
	}
	return choice.Choice(ctx, state, instructions, options...)
}

type memoEntry struct {
	res decision.ChoiceResult
	err error
}

type memoDecider struct {
	mu    sync.Mutex
	cache map[string]memoEntry
}

func newMemoDecider() *memoDecider {
	return &memoDecider{cache: make(map[string]memoEntry)}
}

func (m *memoDecider) wrap(model string, inner transpile.Decider) transpile.Decider {
	return &wrappedMemoDecider{model: model, inner: inner, memo: m}
}

type wrappedMemoDecider struct {
	model string
	inner transpile.Decider
	memo  *memoDecider
}

func (w *wrappedMemoDecider) Choice(ctx context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error) {
	var b strings.Builder
	b.WriteString(w.model)
	b.WriteByte(0)
	b.WriteString(state)
	b.WriteByte(0)
	b.WriteString(instructions)
	for _, opt := range options {
		b.WriteByte(0)
		b.WriteString(opt.Label)
		b.WriteByte('=')
		b.WriteString(opt.Description)
	}
	key := b.String()

	w.memo.mu.Lock()
	if ent, ok := w.memo.cache[key]; ok {
		w.memo.mu.Unlock()
		return ent.res, ent.err
	}
	w.memo.mu.Unlock()

	res, err := w.inner.Choice(ctx, state, instructions, options...)
	w.memo.mu.Lock()
	w.memo.cache[key] = memoEntry{res: res, err: err}
	w.memo.mu.Unlock()
	return res, err
}

// ComputeBarrierSweep evaluates every case across all confidence barriers
// (preserving Passed + FailClosed + Failed == TotalCases at every barrier).
func ComputeBarrierSweep(cases []Case, customBarriers []float64, activeBarrier, minMargin float64) []BarrierPoint {
	barriers := buildBarrierList(customBarriers, activeBarrier)
	points := make([]BarrierPoint, len(barriers))
	for i, b := range barriers {
		var passed, failClosed, failed int
		for _, c := range cases {
			switch ClassifyCaseAtBarrier(c, b, minMargin) {
			case "passed":
				passed++
			case "failed":
				failed++
			default:
				failClosed++
			}
		}
		points[i] = BarrierPoint{
			Barrier:    b,
			Passed:     passed,
			FailClosed: failClosed,
			Failed:     failed,
			Total:      len(cases),
			IsCurrent:  math.Abs(b-activeBarrier) < 1e-4,
		}
	}
	return points
}

func buildBarrierList(custom []float64, active float64) []float64 {
	base := slices.Clone(DefaultBarriers)
	if len(custom) > 0 {
		base = slices.Clone(custom)
	}
	if active > 0 {
		found := false
		for _, b := range base {
			if math.Abs(b-active) < 1e-4 {
				found = true
				break
			}
		}
		if !found {
			base = append(base, math.Round(active*100)/100)
		}
	}
	slices.Sort(base)
	return base
}

// ClassifyCaseAtBarrier projects whether case c would result in "passed",
// "fail_closed", or "failed" at confidence barrier B and margin floor M.
func ClassifyCaseAtBarrier(c Case, barrier, minMargin float64) string {
	t1Has, t1Acc, t1Sel := tierAcceptsAt(c.Tier1Traces, barrier, minMargin)
	t2Has, t2Acc, t2Sel := tierAcceptsAt(c.Tier2Traces, barrier, minMargin)

	if !t1Has && !t2Has {
		switch c.Status {
		case "PASS_T1", "PASS_T2", "PASS_T3":
			return "passed"
		case "WRONG":
			return "failed"
		default:
			return "fail_closed"
		}
	}

	switch c.Status {
	case "PASS_T1":
		if t1Acc {
			return "passed"
		}
		if t2Has && t2Acc {
			return "passed"
		}
		if hasVerifiedTier3(c.Tier3Traces) {
			return "passed"
		}
		return "fail_closed"

	case "PASS_T2":
		if t1Has && t1Acc {
			if tier1MatchesTier2(t1Sel, c.Tier2Traces) {
				return "passed"
			}
			return "failed"
		}
		if t2Has && t2Acc {
			return "passed"
		}
		if hasVerifiedTier3(c.Tier3Traces) {
			return "passed"
		}
		return "fail_closed"

	case "PASS_T3":
		if t1Has && t1Acc {
			if selectionsMatchExpectation(c, t1Sel) {
				return "passed"
			}
			return "failed"
		}
		if t2Has && t2Acc {
			if selectionsMatchExpectation(c, t2Sel) {
				return "passed"
			}
			return "failed"
		}
		return "passed"

	case "WRONG":
		if t2Has {
			if t1Has && t1Acc {
				if selectionsMatchExpectation(c, t1Sel) {
					return "passed"
				}
				return "failed"
			}
			if t2Acc {
				return "failed"
			}
			if hasVerifiedTier3(c.Tier3Traces) {
				return "failed"
			}
			return "fail_closed"
		}
		if t1Has && t1Acc {
			return "failed"
		}
		if hasVerifiedTier3(c.Tier3Traces) {
			return "failed"
		}
		return "fail_closed"

	default: // "FAIL_CLOSED"
		if t1Has && t1Acc {
			if selectionsMatchExpectation(c, t1Sel) {
				return "passed"
			}
			return "failed"
		}
		if t2Has && t2Acc {
			if selectionsMatchExpectation(c, t2Sel) {
				return "passed"
			}
			return "failed"
		}
		return "fail_closed"
	}
}

func isModelDecisionTrace(tr transpile.Trace) bool {
	if tr.Method == "tier3" {
		return false
	}
	return tr.State != "" || tr.FwdSelected != "" || tr.RevSelected != "" || len(tr.FwdProbs) > 0
}

func latestTracesByDest(traces []transpile.Trace) []transpile.Trace {
	if len(traces) <= 1 {
		return traces
	}
	idxByDest := make(map[string]int, len(traces))
	ordered := make([]transpile.Trace, 0, len(traces))
	for i, tr := range traces {
		key := tr.Dest
		if key == "" {
			key = fmt.Sprintf("#%d", i)
		}
		if prev, ok := idxByDest[key]; ok {
			ordered[prev] = tr
		} else {
			idxByDest[key] = len(ordered)
			ordered = append(ordered, tr)
		}
	}
	return ordered
}

func tierAcceptsAt(traces []transpile.Trace, barrier, minMargin float64) (hasModel bool, accepted bool, selected map[string]string) {
	selected = make(map[string]string)
	for _, tr := range latestTracesByDest(traces) {
		if !isModelDecisionTrace(tr) {
			continue
		}
		hasModel = true
		avgConf := (float64(tr.FwdConf) + float64(tr.RevConf)) / 2.0
		avgMargin := (float64(tr.FwdMargin) + float64(tr.RevMargin)) / 2.0
		if tr.FwdSelected == "" || tr.FwdSelected != tr.RevSelected || avgConf+1e-9 < barrier || avgMargin+1e-9 < minMargin {
			return true, false, nil
		}
		selected[tr.Dest] = tr.FwdSelected
	}
	return hasModel, hasModel, selected
}

func hasVerifiedTier3(traces []transpile.Trace) bool {
	for _, tr := range traces {
		if tr.Method == "tier3" && tr.Selected == "verified" {
			return true
		}
	}
	return false
}

func tier1MatchesTier2(t1Sel map[string]string, t2Traces []transpile.Trace) bool {
	t2ByDest := make(map[string]string, len(t2Traces))
	for _, tr := range t2Traces {
		if tr.Selected != "" && (tr.Method == "model" || tr.Method == "lockfile") {
			t2ByDest[tr.Dest] = tr.Selected
		}
	}
	for dest, sel := range t1Sel {
		if t2Sel, ok := t2ByDest[dest]; ok && t2Sel != sel {
			return false
		}
	}
	return true
}

func selectionsMatchExpectation(c Case, sel map[string]string) bool {
	if len(c.WantSubs) > 0 {
		for dest, chosen := range sel {
			field := dest
			if dot := strings.LastIndexByte(dest, '.'); dot >= 0 && dot+1 < len(dest) {
				field = strings.TrimSuffix(dest[dot+1:], "[i]")
			}
			matchedSpecific := false
			sawFieldRule := false
			for _, w := range c.WantSubs {
				if field != "" && strings.Contains(w, field+":") {
					sawFieldRule = true
					if strings.Contains(w, chosen) {
						matchedSpecific = true
					}
				}
			}
			if sawFieldRule {
				if !matchedSpecific {
					return false
				}
				continue
			}
			matchedAny := false
			for _, w := range c.WantSubs {
				if strings.Contains(w, chosen) {
					matchedAny = true
					break
				}
			}
			if !matchedAny {
				return false
			}
		}
		return true
	}
	if len(c.origSelections) > 0 {
		for dest, chosen := range sel {
			if want, ok := c.origSelections[dest]; ok && chosen != want {
				return false
			}
		}
		return true
	}
	return false
}

func mergeLSPDocs(dst map[string]string, traces []transpile.Trace) {
	for _, tr := range traces {
		for k, v := range tr.LSPDocs {
			dst[k] = v
		}
	}
}

func recomputeSummary(rep *Report) {
	rep.TotalCases = len(rep.Cases)
	rep.PassedT1 = 0
	rep.PassedT2 = 0
	rep.PassedT3 = 0
	rep.FailClosed = 0
	rep.Wrong = 0
	rep.Tier1TimeMs = 0
	rep.Tier2TimeMs = 0
	rep.Tier3TimeMs = 0
	rep.TotalTimeMs = 0

	for _, c := range rep.Cases {
		switch c.Status {
		case "PASS_T1":
			rep.PassedT1++
		case "PASS_T2":
			rep.PassedT2++
		case "PASS_T3":
			rep.PassedT3++
		case "WRONG":
			rep.Wrong++
		default:
			rep.FailClosed++
		}
		rep.Tier1TimeMs += c.Tier1Ms
		rep.Tier2TimeMs += c.Tier2Ms
		rep.Tier3TimeMs += c.Tier3Ms
		rep.TotalTimeMs += c.TotalMs
	}
}

func normalizeReport(rep *Report) {
	if rep.Tier1Model == "" {
		rep.Tier1Model = defaultTier1Model
	}
	if rep.Tier2Model == "" {
		rep.Tier2Model = defaultTier2Model
	}
	if !rep.EnableTier2 && rep.Tier2Model != "" {
		rep.EnableTier2 = true
	}
	if rep.Tier3Model != "" {
		rep.EnableTier3 = true
	}
	if rep.MinConfidence == 0 {
		rep.MinConfidence = defaultMinConfidence
	}
	for i := range rep.Cases {
		c := &rep.Cases[i]
		if c.LSPDocs == nil {
			c.LSPDocs = make(map[string]string)
		}
		if c.GitHubSnippet == "" {
			if sn, ok := embeddedGitHubSnippets[fmt.Sprintf("%d", c.ID)]; ok {
				c.GitHubSnippet = sn.Code
				c.GitHubStartLine = sn.StartLine
				c.GitHubFocusLine = sn.FocusLine
			}
		}
		c.origStatus = c.Status
		if c.Status == "PASS_T1" || c.Status == "PASS_T2" {
			sel := make(map[string]string)
			for _, tr := range c.Tier1Traces {
				if tr.Method == "model" && tr.Selected != "" {
					sel[tr.Dest] = tr.Selected
				}
			}
			for _, tr := range c.Tier2Traces {
				if tr.Method == "model" && tr.Selected != "" {
					sel[tr.Dest] = tr.Selected
				}
			}
			c.origSelections = sel
		}
	}
	recomputeSummary(rep)
	if rep.BarrierStats == nil {
		rep.BarrierStats = make(map[string]BarrierStats)
	}
	if len(rep.Cases) > 0 {
		bKey := barrierKey(rep.MinConfidence)
		if _, ok := rep.BarrierStats[bKey]; !ok {
			rep.BarrierStats[bKey] = barrierStatsFromReport(rep.MinConfidence, *rep)
		}
	}
	rep.BarrierSweep = ComputeBarrierSweep(rep.Cases, nil, rep.MinConfidence, rep.MinMargin)
	applyBarrierStatsToSweep(rep.BarrierSweep, rep.BarrierStats)
}

func cloneReport(rep Report) Report {
	out := rep
	out.BarrierSweep = slices.Clone(rep.BarrierSweep)
	out.BarrierStats = maps.Clone(rep.BarrierStats)
	out.Cases = make([]Case, len(rep.Cases))
	for i, c := range rep.Cases {
		out.Cases[i] = c
		out.Cases[i].Tier1Traces = slices.Clone(c.Tier1Traces)
		out.Cases[i].Tier2Traces = slices.Clone(c.Tier2Traces)
		out.Cases[i].Tier3Traces = slices.Clone(c.Tier3Traces)
		out.Cases[i].WantSubs = slices.Clone(c.WantSubs)
		if c.LSPDocs != nil {
			docs := make(map[string]string, len(c.LSPDocs))
			for k, v := range c.LSPDocs {
				docs[k] = v
			}
			out.Cases[i].LSPDocs = docs
		}
		if c.origSelections != nil {
			sel := make(map[string]string, len(c.origSelections))
			for k, v := range c.origSelections {
				sel[k] = v
			}
			out.Cases[i].origSelections = sel
		}
	}
	return out
}

// LoadReport loads an embedded REPORT JSON object from an HTML dashboard file
// (or a raw JSON file), falling back to the built-in 5-case suite if the path
// does not exist.
func LoadReport(path string) (Report, bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return BuiltinFallbackReport(), true, nil
		}
		return Report{}, false, fmt.Errorf("read report %s: %w", path, err)
	}

	text := strings.TrimSpace(string(raw))
	var jsonReader io.Reader
	if strings.HasPrefix(text, "{") {
		jsonReader = strings.NewReader(text)
	} else {
		const marker = "const REPORT ="
		idx := strings.Index(text, marker)
		if idx < 0 {
			return Report{}, false, fmt.Errorf("report %s: missing 'const REPORT =' JSON payload", path)
		}
		rest := text[idx+len(marker):]
		brace := strings.IndexByte(rest, '{')
		if brace < 0 {
			return Report{}, false, fmt.Errorf("report %s: malformed REPORT JSON object", path)
		}
		jsonReader = strings.NewReader(rest[brace:])
	}

	var rep Report
	if err := json.NewDecoder(jsonReader).Decode(&rep); err != nil {
		return Report{}, false, fmt.Errorf("decode report %s: %w", path, err)
	}
	normalizeReport(&rep)
	return rep, false, nil
}

// BuiltinFallbackReport returns 5 curated real-world GitHub decide cases when
// no generated dashboard HTML file is present on disk.
func BuiltinFallbackReport() Report {
	rep := Report{
		GeneratedAt:   time.Now().Format("2006-01-02 15:04:05 MST"),
		Tier1Model:    defaultTier1Model,
		Tier2Model:    defaultTier2Model,
		EnableTier2:   true,
		MinConfidence: defaultMinConfidence,
		MinMargin:     defaultMinMargin,
		Cases: []Case{
			{
				ID:        1,
				Repo:      "google/go-github",
				Source:    "github/git_commits.go:139",
				SourceURL: "https://github.com/google/go-github/blob/master/github/git_commits.go#L139",
				Name:      "CreateCommit (struct + slice + ptr)",
				Status:    "FAIL_CLOSED",
				ErrorText: "Ready — click Run All Cases to execute transpiler",
				InputCode: `package p

import "gollm/decide"

type CommitID string
type WebURL string
type CommitAuthor struct{ Name, Email string }
type Tree struct {
	URL WebURL
	SHA CommitID
}
type Commit struct {
	HTMLURL           *WebURL
	Message           *string
	SHA               *CommitID
	Author, Committer *CommitAuthor
	Tree              *Tree
	Parents           []*Commit
}
type CreateCommitBody struct {
	Author, Committer *CommitAuthor
	Message           *string
	Tree              *CommitID
	Parents           []CommitID
}

func AssembleCommit(c Commit) CreateCommitBody {
	return CreateCommitBody{
		Author:    c.Author,
		Committer: c.Committer,
		Message:   c.Message,
		Tree:      decide.From[*CommitID](c.Tree),
		Parents:   decide.From[[]CommitID](c.Parents),
	}
}`,
				WantSubs: []string{"c.Tree.SHA", "*item.SHA", "make([]CommitID, len(c.Parents))"},
			},
			{
				ID:        2,
				Repo:      "go-gitea/gitea",
				Source:    "services/convert/convert.go:38",
				SourceURL: "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L38",
				Name:      "ToEmail (bool renamed fields)",
				Status:    "FAIL_CLOSED",
				ErrorText: "Ready — click Run All Cases to execute transpiler",
				InputCode: `package p

import "gollm/decide"

type EmailAddress struct {
	Email       string
	IsActivated bool // whether the email address has been verified
	IsPrimary   bool // whether this is the user's primary email
}
type APIEmail struct {
	Email    string
	Verified bool
	Primary  bool
}

func ToEmail(e EmailAddress) APIEmail { return decide.From[APIEmail](e) }`,
				WantSubs: []string{"Email: e.Email", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
			},
			{
				ID:        3,
				Repo:      "go-gitea/gitea",
				Source:    "services/convert/convert.go:47",
				SourceURL: "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L47",
				Name:      "ToEmailSearch (4 renamed fields, string+bool+int64)",
				Status:    "FAIL_CLOSED",
				ErrorText: "Ready — click Run All Cases to execute transpiler",
				InputCode: `package p

import "gollm/decide"

type SearchEmailResult struct {
	UID         int64 // user ID owning the email
	Email       string
	Name        string // username of the owner
	IsActivated bool   // whether the email address has been verified
	IsPrimary   bool   // whether this is the user's primary email
}
type APIEmail struct {
	Email, UserName   string
	UserID            int64
	Verified, Primary bool
}

func ToEmailSearch(e SearchEmailResult) APIEmail { return decide.From[APIEmail](e) }`,
				WantSubs: []string{"Email: e.Email", "UserName: e.Name", "UserID: e.UID", "Verified: e.IsActivated", "Primary: e.IsPrimary"},
			},
			{
				ID:        4,
				Repo:      "go-gitea/gitea",
				Source:    "services/convert/convert.go:114",
				SourceURL: "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L114",
				Name:      "getAllowListUserNames (int64 map index)",
				Status:    "FAIL_CLOSED",
				ErrorText: "Ready — click Run All Cases to execute transpiler",
				InputCode: `package p

import "gollm/decide"

type User struct {
	Name, Email string
	ID          int64
}

func IndexUsers(users []*User) map[int64]*User {
	usersByID := decide.From[map[int64]*User](users)
	return usersByID
}`,
				WantSubs: []string{"make(map[int64]*User, len(users))", "[item.ID] = item"},
			},
			{
				ID:        5,
				Repo:      "go-gitea/gitea",
				Source:    "services/convert/convert.go:271",
				SourceURL: "https://github.com/go-gitea/gitea/blob/main/services/convert/convert.go#L271",
				Name:      "ToPublicKey (renamed Key<-Content, Title<-Name + override)",
				Status:    "FAIL_CLOSED",
				ErrorText: "Ready — click Run All Cases to execute transpiler",
				InputCode: `package p

import "gollm/decide"

type PublicKey struct {
	ID          int64
	Name        string // display title of the SSH key
	Fingerprint string // SHA256 fingerprint
	Content     string // raw public key material
}
type APIPublicKey struct {
	ID                           int64
	Key, URL, Title, Fingerprint string
}

func ToPublicKey(apiLink string, key PublicKey) APIPublicKey {
	return decide.From[APIPublicKey](key, APIPublicKey{
		URL: apiLink,
	})
}`,
				WantSubs: []string{"ID: key.ID", "Key: key.Content", "Title: key.Name", "Fingerprint: key.Fingerprint", "URL: apiLink"},
			},
		},
	}
	normalizeReport(&rep)
	return rep
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func main() {
	addr := flag.String("addr", defaultAddr, "HTTP listen address")
	reportPath := flag.String("report", defaultReportPath, "path to generated dashboard HTML or JSON report")
	flag.Parse()

	rep, isFallback, err := LoadReport(*reportPath)
	if err != nil {
		log.Fatalf("gollm-runner: %v", err)
	}
	if isFallback {
		log.Printf("report %q not found; loaded %d built-in fallback cases", *reportPath, rep.TotalCases)
	} else {
		log.Printf("loaded %d cases from %s (T1=%d, T2=%d, T3=%d, FailClosed=%d, Wrong=%d)",
			rep.TotalCases, *reportPath, rep.PassedT1, rep.PassedT2, rep.PassedT3, rep.FailClosed, rep.Wrong)
	}

	srv := NewServer(rep, transpile.Options{}, nil)
	log.Printf("gollm-runner listening at http://%s", *addr)
	if err := http.ListenAndServe(*addr, srv.Handler()); err != nil {
		log.Fatalf("gollm-runner server error: %v", err)
	}
}
