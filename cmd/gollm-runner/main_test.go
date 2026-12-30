package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

type scriptedDecision struct {
	fwdSelected string
	fwdConf     decision.Probability
	revSelected string
	revConf     decision.Probability
}

// statefulMockDecider implements transpile.Decider with per-state forward/reverse tracking.
type statefulMockDecider struct {
	mu           sync.Mutex
	calls        int
	sawDocInOpts bool
	revNext      map[string]bool
	rules        map[string]scriptedDecision
}

func newStatefulMockDecider(rules map[string]scriptedDecision) *statefulMockDecider {
	return &statefulMockDecider{
		revNext: make(map[string]bool),
		rules:   rules,
	}
}

func (m *statefulMockDecider) Choice(_ context.Context, state, _ string, options ...decision.Option) (decision.ChoiceResult, error) {
	m.mu.Lock()
	m.calls++
	for _, opt := range options {
		if strings.Contains(opt.Description, "(") {
			m.sawDocInOpts = true
		}
	}
	useRev := m.revNext[state]
	m.revNext[state] = !useRev
	m.mu.Unlock()

	var matched *scriptedDecision
	for substr, rule := range m.rules {
		if strings.Contains(state, substr) {
			r := rule
			matched = &r
			break
		}
	}
	if matched == nil {
		p := decision.Probability(1.0 / float64(len(options)))
		probs := make([]decision.OptionProbability, len(options))
		for i, o := range options {
			probs[i] = decision.OptionProbability{Label: o.Label, Probability: p}
		}
		return decision.ChoiceResult{
			Selected:      options[0].Label,
			Confidence:    p,
			Probabilities: probs,
		}, nil
	}

	sel := matched.fwdSelected
	conf := matched.fwdConf
	if useRev {
		sel = matched.revSelected
		conf = matched.revConf
	}

	rem := decision.Probability(0)
	if len(options) > 1 {
		rem = (1.0 - conf) / decision.Probability(len(options)-1)
	}
	probs := make([]decision.OptionProbability, len(options))
	for i, o := range options {
		p := rem
		if o.Label == sel {
			p = conf
		}
		probs[i] = decision.OptionProbability{Label: o.Label, Probability: p}
	}
	return decision.ChoiceResult{
		Selected:      sel,
		Confidence:    conf,
		Probabilities: probs,
	}, nil
}

type mockTier3Gen struct {
	code string
	err  error
}

func (g *mockTier3Gen) GenerateGo(_ context.Context, _ transpile.Tier3Request) (string, error) {
	return g.code, g.err
}

func buildTestCases() []Case {
	return []Case{
		// Case 1: Deterministic exact-match + semantic type
		{
			ID:        1,
			Repo:      "example/det",
			Source:    "det.go:10",
			SourceURL: "https://github.com/example/det/blob/main/det.go#L10",
			Name:      "DeterministicUser",
			Status:    "FAIL_CLOSED",
			InputCode: `package p

import "gollm/decide"

type UserID int64
type Src struct {
	ID   UserID
	Name string
}
type Dst struct {
	ID   UserID
	Name string
}

func MapUser(s Src) Dst { return decide.From[Dst](s) }`,
			WantSubs: []string{"ID: s.ID", "Name: s.Name"},
		},
		// Case 2: High-confidence Tier 1 match (conf=0.85, margin=0.70)
		{
			ID:        2,
			Repo:      "example/high",
			Source:    "high.go:20",
			SourceURL: "https://github.com/example/high/blob/main/high.go#L20",
			Name:      "HighConfEmail",
			Status:    "FAIL_CLOSED",
			InputCode: `package p

import "gollm/decide"

type SrcEmail struct {
	Email       string
	IsActivated bool // whether verified
	IsPrimary   bool // whether primary
	Label       string
}
type DstEmail struct {
	Email    string
	Verified bool
}

func ToEmail(e SrcEmail) DstEmail { return decide.From[DstEmail](e) }`,
			WantSubs: []string{"Email: e.Email", "Verified: e.IsActivated"},
		},
		// Case 3: Borderline Tier 1 match (conf=0.60, margin=0.45)
		{
			ID:     3,
			Repo:   "example/border",
			Source: "border.go:30",
			Name:   "BorderlineArtifact",
			Status: "FAIL_CLOSED",
			InputCode: `package p

import "gollm/decide"

type SrcArtifact struct {
	ArtifactName string // display title of the artifact
	Tag          string // release tag
}
type DstArtifact struct {
	Title string
}

func ToArtifact(a SrcArtifact) DstArtifact { return decide.From[DstArtifact](a) }`,
			WantSubs: []string{"Title: a.ArtifactName"},
		},
		// Case 4: Tier 1 disagrees (fwd != rev), Tier 2 succeeds
		{
			ID:     4,
			Repo:   "example/t2",
			Source: "t2.go:40",
			Name:   "Tier2Escalation",
			Status: "FAIL_CLOSED",
			InputCode: `package p

import "gollm/decide"

type SrcKey struct {
	KeyTitle string // short title of the key
	BodyText string // secret key body payload
}
type DstKey struct {
	SecretBody string
}

func ToKey(k SrcKey) DstKey { return decide.From[DstKey](k) }`,
			WantSubs: []string{"SecretBody: k.BodyText"},
		},
		// Case 5: Low-confidence wrong emission at 0.35 (safe fail-closed at 0.55)
		{
			ID:     5,
			Repo:   "example/wrong",
			Source: "wrong.go:50",
			Name:   "LowConfWrongKey",
			Status: "FAIL_CLOSED",
			InputCode: `package p

import "gollm/decide"

type RawKey struct {
	DisplayName string // human-readable label
	Material    string // encoded key material
}
type OutKey struct {
	Key string
}

func ConvertKey(k RawKey) OutKey { return decide.From[OutKey](k) }`,
			WantSubs: []string{"Key: k.Material"},
		},
	}
}

func newTestMockServer(t *testing.T) (*Server, *statefulMockDecider, *statefulMockDecider) {
	t.Helper()
	t1 := newStatefulMockDecider(map[string]scriptedDecision{
		"verified": {
			fwdSelected: "IsActivated", fwdConf: 0.85,
			revSelected: "IsActivated", revConf: 0.85,
		},
		"title": {
			fwdSelected: "ArtifactName", fwdConf: 0.60,
			revSelected: "ArtifactName", revConf: 0.60,
		},
		"secret body": {
			fwdSelected: "KeyTitle", fwdConf: 0.45,
			revSelected: "BodyText", revConf: 0.45,
		},
		"key": {
			// Wrong field with low confidence 0.40 (margin = 0.40 - 0.60? No: rem = 0.60 -> margin = -0.20 if conf=0.40!
			// Use 2 options? With 2 options, conf=0.72 gives margin=0.44, wait: if conf=0.40 for 2 options, rem=0.60.
			// Use 3 candidates or conf=0.72? Wait: if we want conf=0.40 and margin >= 0.40, we need 3+ options, OR test with min_margin=0.0!)
			fwdSelected: "DisplayName", fwdConf: 0.40,
			revSelected: "DisplayName", revConf: 0.40,
		},
	})
	t2 := newStatefulMockDecider(map[string]scriptedDecision{
		"secret body": {
			fwdSelected: "BodyText", fwdConf: 0.90,
			revSelected: "BodyText", revConf: 0.90,
		},
		"key": {
			fwdSelected: "KeyTitle", fwdConf: 0.30,
			revSelected: "Material", revConf: 0.30,
		},
	})

	rep := Report{
		Tier1Model:    "mock-t1",
		Tier2Model:    "mock-t2",
		EnableTier2:   true,
		MinConfidence: 0.55,
		MinMargin:     0.40,
		Cases:         buildTestCases(),
	}
	opts := transpile.Options{
		Decider:         t1,
		FallbackDecider: t2,
	}
	return NewServer(rep, opts, nil), t1, t2
}

func TestServerEndpointsAndMockTranspile(t *testing.T) {
	srv, _, _ := newTestMockServer(t)
	h := srv.Handler()

	// 1. GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"Confidence Threshold (0.05 steps)", "Run 100 Tests", "btnCancel", "barrierChart"} {
		if !strings.Contains(body, want) {
			t.Fatalf("GET / HTML missing %q", want)
		}
	}

	// 2. GET /api/report
	req = httptest.NewRequest(http.MethodGet, "/api/report", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/report status = %d, want 200", rec.Code)
	}
	var initial Report
	if err := json.Unmarshal(rec.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode /api/report: %v", err)
	}
	if initial.TotalCases != 5 {
		t.Fatalf("initial TotalCases = %d, want 5", initial.TotalCases)
	}
	if len(initial.BarrierSweep) != len(DefaultBarriers) {
		t.Fatalf("initial BarrierSweep len = %d, want %d", len(initial.BarrierSweep), len(DefaultBarriers))
	}

	// 3. POST /api/run at default min_confidence=0.55, min_margin=0.40
	zeroMargin := 0.0
	runReq := RunRequest{
		MinConfidence: 0.55,
		MinMargin:     &zeroMargin,
		Tier1Model:    "mock-t1",
		Tier2Model:    "mock-t2",
	}
	payload, _ := json.Marshal(runReq)
	req = httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/run status = %d, body=%s", rec.Code, rec.Body.String())
	}

	var after Report
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatalf("decode POST /api/run response: %v", err)
	}
	// Expected: Case 1 (PASS_T1), Case 2 (PASS_T1), Case 3 (PASS_T1, conf=0.60 >= 0.55),
	// Case 4 (PASS_T2), Case 5 (FAIL_CLOSED, conf=0.40 < 0.55)
	if after.PassedT1 != 3 || after.PassedT2 != 1 || after.FailClosed != 1 || after.Wrong != 0 {
		t.Fatalf("unexpected summary: T1=%d T2=%d FC=%d Wrong=%d", after.PassedT1, after.PassedT2, after.FailClosed, after.Wrong)
	}
	if after.MinMargin != 0.0 {
		t.Fatalf("MinMargin = %v, want 0.0", after.MinMargin)
	}

	// Check barrier sweep invariants across all barriers
	for _, pt := range after.BarrierSweep {
		sum := pt.Passed + pt.FailClosed + pt.Failed
		if sum != after.TotalCases {
			t.Fatalf("barrier %.2f: Passed(%d)+FailClosed(%d)+Failed(%d) = %d != %d",
				pt.Barrier, pt.Passed, pt.FailClosed, pt.Failed, sum, after.TotalCases)
		}
	}

	// At barrier 0.35 (below Case 5's 0.40), Case 5 emits DisplayName instead of Material -> Failed=1!
	// At barrier 0.65 (above Case 3's 0.60), Case 3 moves into FailClosed!
	byBarrier := make(map[float64]BarrierPoint)
	for _, pt := range after.BarrierSweep {
		byBarrier[pt.Barrier] = pt
	}
	if pt := byBarrier[0.35]; pt.Failed != 1 {
		t.Fatalf("barrier 0.35: Failed = %d, want 1 (wrong emission at low barrier); pt=%+v", pt.Failed, pt)
	}
	if pt := byBarrier[0.55]; pt.Passed != 4 || pt.FailClosed != 1 || pt.Failed != 0 {
		t.Fatalf("barrier 0.55: got %+v, want Passed=4 FailClosed=1 Failed=0", pt)
	}
	if pt := byBarrier[0.65]; pt.Passed != 3 || pt.FailClosed != 2 || pt.Failed != 0 {
		t.Fatalf("barrier 0.65: got %+v, want Passed=3 FailClosed=2 Failed=0", pt)
	}
	if pt := byBarrier[0.90]; pt.Passed != 2 || pt.FailClosed != 3 || pt.Failed != 0 {
		// Case 1 (deterministic) + Case 4 (T2 conf=0.90) pass; Case 2 (0.85) & Case 3 (0.60) & Case 5 fail closed
		t.Fatalf("barrier 0.90: got %+v, want Passed=2 FailClosed=3 Failed=0", pt)
	}

	// 4. Re-run at min_confidence=0.35 -> Case 5 actually emits WRONG via transpile.File
	runReqLow := RunRequest{
		CaseIDs:       []int{5},
		MinConfidence: 0.35,
		MinMargin:     &zeroMargin,
		Tier1Model:    "mock-t1",
		Tier2Model:    "mock-t2",
	}
	payloadLow, _ := json.Marshal(runReqLow)
	req = httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(payloadLow))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/run case 5 status = %d", rec.Code)
	}
	var afterLow Report
	if err := json.Unmarshal(rec.Body.Bytes(), &afterLow); err != nil {
		t.Fatalf("decode afterLow: %v", err)
	}
	if afterLow.Wrong != 1 || afterLow.Cases[4].Status != "WRONG" {
		t.Fatalf("expected Case 5 WRONG at 0.35, got status=%s wrong=%d", afterLow.Cases[4].Status, afterLow.Wrong)
	}
	// Verify Case 1..4 were preserved!
	if afterLow.PassedT1 != 3 || afterLow.PassedT2 != 1 {
		t.Fatalf("expected preserved T1=3 T2=1, got T1=%d T2=%d", afterLow.PassedT1, afterLow.PassedT2)
	}
}

func TestBarrierSweepMonotonicity(t *testing.T) {
	// Construct cases with varying T1 confidences (0.30, 0.50, 0.62, 0.75, 0.85)
	// and disable T2 so raising the confidence barrier monotonically moves cases into FailClosed.
	cases := []Case{
		{
			ID: 1, Status: "PASS_T1",
			Tier1Traces: []transpile.Trace{{
				Dest: "A", Method: "model", State: "s",
				FwdSelected: "X", RevSelected: "X",
				FwdConf: 0.30, RevConf: 0.30, FwdMargin: 0.50, RevMargin: 0.50,
			}},
		},
		{
			ID: 2, Status: "PASS_T1",
			Tier1Traces: []transpile.Trace{{
				Dest: "B", Method: "model", State: "s",
				FwdSelected: "X", RevSelected: "X",
				FwdConf: 0.50, RevConf: 0.50, FwdMargin: 0.50, RevMargin: 0.50,
			}},
		},
		{
			ID: 3, Status: "PASS_T1",
			Tier1Traces: []transpile.Trace{{
				Dest: "C", Method: "model", State: "s",
				FwdSelected: "X", RevSelected: "X",
				FwdConf: 0.62, RevConf: 0.62, FwdMargin: 0.50, RevMargin: 0.50,
			}},
		},
		{
			ID: 4, Status: "PASS_T1",
			Tier1Traces: []transpile.Trace{{
				Dest: "D", Method: "model", State: "s",
				FwdSelected: "X", RevSelected: "X",
				FwdConf: 0.75, RevConf: 0.75, FwdMargin: 0.50, RevMargin: 0.50,
			}},
		},
		{
			ID: 5, Status: "WRONG",
			Tier1Traces: []transpile.Trace{{
				Dest: "E", Method: "model", State: "s",
				FwdSelected: "Bad", RevSelected: "Bad",
				FwdConf: 0.48, RevConf: 0.48, FwdMargin: 0.50, RevMargin: 0.50,
			}},
		},
	}

	sweep := ComputeBarrierSweep(cases, nil, 0.57, 0.40)
	if len(sweep) != len(DefaultBarriers)+1 {
		t.Fatalf("expected custom active barrier 0.57 inserted, got len=%d", len(sweep))
	}

	prevFC := -1
	prevPassed := len(cases) + 1
	foundCurrent := 0
	for _, pt := range sweep {
		if pt.Passed+pt.FailClosed+pt.Failed != len(cases) {
			t.Fatalf("barrier %.2f sum mismatch: %+v", pt.Barrier, pt)
		}
		if pt.FailClosed < prevFC {
			t.Fatalf("FailClosed was not monotonic at %.2f: %d < %d", pt.Barrier, pt.FailClosed, prevFC)
		}
		if pt.Passed > prevPassed {
			t.Fatalf("Passed increased when raising barrier at %.2f: %d > %d", pt.Barrier, pt.Passed, prevPassed)
		}
		if pt.IsCurrent {
			foundCurrent++
			if pt.Barrier != 0.57 {
				t.Fatalf("IsCurrent set on wrong barrier %.2f", pt.Barrier)
			}
		}
		prevFC = pt.FailClosed
		prevPassed = pt.Passed
	}
	if foundCurrent != 1 {
		t.Fatalf("foundCurrent = %d, want 1", foundCurrent)
	}
}

func TestTier3FallbackAndDisableContextAndRealSweep(t *testing.T) {
	t1 := newStatefulMockDecider(map[string]scriptedDecision{
		"primary": {
			fwdSelected: "Alpha", fwdConf: 0.85,
			revSelected: "Alpha", revConf: 0.85,
		},
		"key": {
			fwdSelected: "DisplayName", fwdConf: 0.40,
			revSelected: "Material", revConf: 0.40,
		},
	})
	t3 := &mockTier3Gen{
		code: `package p
type RawKey struct {
	DisplayName string // human-readable label
	Material    string // encoded key material
}
type OutKey struct {
	Key string
}
func ConvertKey(k RawKey) OutKey {
	return OutKey{Key: k.Material}
}`,
	}

	rep := Report{
		Tier1Model:  "mock-t1",
		EnableTier2: false,
		Cases: []Case{
			{
				ID:     1,
				Repo:   "example/ctx",
				Source: "ctx.go:1",
				Name:   "WithDocComment",
				Status: "FAIL_CLOSED",
				InputCode: `package p

import "gollm/decide"

type Src struct {
	Alpha string // primary identifier
	Beta  string // secondary label
}
type Dst struct {
	Primary string
}

func Map(s Src) Dst { return decide.From[Dst](s) }`,
			},
			{
				ID:     2,
				Repo:   "example/t3",
				Source: "t3.go:1",
				Name:   "Tier3ConvertKey",
				Status: "FAIL_CLOSED",
				InputCode: `package p

import "gollm/decide"

type RawKey struct {
	DisplayName string // human-readable label
	Material    string // encoded key material
}
type OutKey struct {
	Key string
}

func ConvertKey(k RawKey) OutKey { return decide.From[OutKey](k) }`,
				WantSubs: []string{"Key: k.Material", "// gollm:tier3-review"},
			},
		},
	}

	srv := NewServer(rep, transpile.Options{
		Decider:        t1,
		Tier3Generator: t3,
	}, nil)
	h := srv.Handler()

	enableT2 := false
	runReq := RunRequest{
		MinConfidence:  0.55,
		Tier1Model:     "mock-t1",
		EnableTier2:    &enableT2,
		EnableTier3:    true,
		Tier3Model:     "mock-qwen3",
		DisableContext: true,
		RunSweep:       true,
	}
	payload, _ := json.Marshal(runReq)
	req := httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(payload))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/run status=%d body=%s", rec.Code, rec.Body.String())
	}

	var out Report
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if t1.sawDocInOpts {
		t.Fatalf("expected DisableContext=true to suppress LSP doc comments in options")
	}
	if out.Cases[1].Status != "PASS_T3" || out.PassedT3 != 1 {
		t.Fatalf("expected Case 2 PASS_T3, got status=%s passed_t3=%d err=%s", out.Cases[1].Status, out.PassedT3, out.Cases[1].ErrorText)
	}
	if len(out.Cases[1].Tier3Traces) != 1 || out.Cases[1].Tier3Traces[0].Method != "tier3" {
		t.Fatalf("expected Tier3Traces populated, got %+v", out.Cases[1].Tier3Traces)
	}
	if len(out.BarrierSweep) != len(DefaultBarriers) {
		t.Fatalf("expected %d sweep points, got %d", len(DefaultBarriers), len(out.BarrierSweep))
	}
	for _, pt := range out.BarrierSweep {
		if pt.Passed+pt.FailClosed+pt.Failed != out.TotalCases {
			t.Fatalf("real sweep sum mismatch at %.2f: %+v", pt.Barrier, pt)
		}
	}
}

func TestLoadReportAndFallback(t *testing.T) {
	// Missing file -> 5-case fallback
	rep, isFallback, err := LoadReport(filepath.Join(t.TempDir(), "does-not-exist.html"))
	if err != nil {
		t.Fatalf("LoadReport missing file error: %v", err)
	}
	if !isFallback {
		t.Fatalf("expected isFallback=true for missing file")
	}
	if rep.TotalCases != 5 || len(rep.Cases) != 5 {
		t.Fatalf("fallback TotalCases=%d len=%d, want 5", rep.TotalCases, len(rep.Cases))
	}
	for _, c := range rep.Cases {
		if c.SourceURL == "" || len(c.WantSubs) == 0 {
			t.Fatalf("fallback case %d missing SourceURL or WantSubs", c.ID)
		}
	}

	// HTML report parsing
	htmlPath := filepath.Join(t.TempDir(), "dash.html")
	htmlContent := `<!doctype html><html><script>const REPORT = {"tier1_model":"coba:68m-ternary","tier2_model":"coba:1b","min_confidence":0.55,"min_margin":0.4,"total_cases":1,"passed_t1":1,"cases":[{"id":1,"repo":"a/b","source":"x.go:1","source_url":"https://github.com/a/b/blob/main/x.go#L1","name":"Case1","status":"PASS_T1","input_code":"package p","output_code":"package p"}]};</script></html>`
	if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o644); err != nil {
		t.Fatalf("write html: %v", err)
	}
	loaded, isFallback, err := LoadReport(htmlPath)
	if err != nil {
		t.Fatalf("LoadReport html error: %v", err)
	}
	if isFallback || loaded.TotalCases != 1 || loaded.Cases[0].SourceURL == "" {
		t.Fatalf("unexpected loaded report: fallback=%v %+v", isFallback, loaded)
	}

	// Also verify loading the repo's real reports/dashboard.html if present.
	repoDash := filepath.Join("..", "..", "reports", "dashboard.html")
	if _, statErr := os.Stat(repoDash); statErr == nil {
		realRep, fb, loadErr := LoadReport(repoDash)
		if loadErr != nil || fb || realRep.TotalCases == 0 {
			t.Fatalf("failed loading repo dashboard.html: fb=%v total=%d err=%v", fb, realRep.TotalCases, loadErr)
		}
	}
}

func TestBarrierStatsPreservedAcrossRuns(t *testing.T) {
	initial := Report{
		MinConfidence: 0.55,
		MinMargin:     0.40,
		Cases: []Case{
			{ID: 1, Name: "Case1", Status: "PASS_T1", Tier1Ms: 12.5, TotalMs: 12.5},
		},
	}
	srv := NewServer(initial, transpile.Options{}, func(_ context.Context, c Case, opts transpile.Options) Case {
		out := c
		out.Status = "PASS_T1"
		if opts.MinConfidence < 0.33 {
			out.Tier1Ms = 30.0
			out.TotalMs = 30.0
		} else {
			out.Tier1Ms = 45.0
			out.TotalMs = 45.0
		}
		return out
	})
	h := srv.Handler()

	runAt := func(conf float64) Report {
		body := fmt.Sprintf(`{"min_confidence":%.2f,"run_sweep":false}`, conf)
		req := httptest.NewRequest(http.MethodPost, "/api/run", strings.NewReader(body))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/run @ %.2f status=%d body=%s", conf, rec.Code, rec.Body.String())
		}
		var out Report
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		return out
	}

	_ = runAt(0.30)
	after35 := runAt(0.35)

	if len(after35.BarrierStats) < 3 {
		t.Fatalf("expected 0.55, 0.30, and 0.35 in BarrierStats, got %+v", after35.BarrierStats)
	}
	if after35.BarrierStats["0.30"].TotalTimeMs != 30.0 {
		t.Fatalf("0.30 TotalTimeMs overwritten: got %v, want 30.0", after35.BarrierStats["0.30"].TotalTimeMs)
	}
	if after35.BarrierStats["0.35"].TotalTimeMs != 45.0 {
		t.Fatalf("0.35 TotalTimeMs = %v, want 45.0", after35.BarrierStats["0.35"].TotalTimeMs)
	}
	if after35.BarrierStats["0.55"].TotalTimeMs != 12.5 {
		t.Fatalf("0.55 initial TotalTimeMs = %v, want 12.5", after35.BarrierStats["0.55"].TotalTimeMs)
	}
}

func TestTierAcceptsAtSupersededIterativeTraces(t *testing.T) {
	c := Case{
		ID:     1,
		Status: "PASS_T2",
		Tier2Traces: []transpile.Trace{
			{
				Dest:        "MetricTarget.Value",
				Method:      "rejected",
				State:       "target value",
				FwdSelected: "TargetValue",
				RevSelected: "TargetValue",
				FwdConf:     0.41,
				RevConf:     0.42,
				FwdMargin:   0.15,
				RevMargin:   0.15,
			},
			{
				Dest:        "MetricTarget.AverageValue",
				Method:      "model",
				State:       "average value",
				FwdSelected: "AverageValue",
				RevSelected: "AverageValue",
				FwdConf:     0.92,
				RevConf:     0.94,
				FwdMargin:   0.85,
				RevMargin:   0.88,
			},
			{
				Dest:     "MetricTarget.Value",
				Method:   "deterministic",
				Selected: "TargetValue",
			},
		},
	}
	got := ClassifyCaseAtBarrier(c, 0.55, 0.40)
	if got != "passed" {
		t.Fatalf("ClassifyCaseAtBarrier with superseded rejected trace = %q, want passed", got)
	}
}
