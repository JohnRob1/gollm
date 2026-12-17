package transpile_test

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gollm/decision"
	"gollm/transpile"
)

//go:embed dashboard.html.tmpl
var dashboardHTMLTemplate string

type dashboardReport struct {
	GeneratedAt   string          `json:"generated_at"`
	Tier1Model    string          `json:"tier1_model"`
	Tier2Model    string          `json:"tier2_model"`
	MinConfidence float64         `json:"min_confidence"`
	MinMargin     float64         `json:"min_margin"`
	GoplsReady    bool            `json:"gopls_ready"`
	GoplsInitMs   float64         `json:"gopls_init_ms"`
	TotalCases    int             `json:"total_cases"`
	PassedT1      int             `json:"passed_t1"`
	PassedT2      int             `json:"passed_t2"`
	FailClosed    int             `json:"fail_closed"`
	Wrong         int             `json:"wrong"`
	TotalTimeMs   float64         `json:"total_time_ms"`
	Tier1TimeMs   float64         `json:"tier1_time_ms"`
	Tier2TimeMs   float64         `json:"tier2_time_ms"`
	Cases         []dashboardCase `json:"cases"`
}

type dashboardCase struct {
	ID         int               `json:"id"`
	Repo       string            `json:"repo"`
	Source     string            `json:"source"`
	SourceURL  string            `json:"source_url"`
	Name       string            `json:"name"`
	Status     string            `json:"status"` // "PASS_T1", "PASS_T2", "FAIL_CLOSED", "WRONG"
	InputCode  string            `json:"input_code"`
	OutputCode string            `json:"output_code"`
	ErrorText  string            `json:"error_text,omitempty"`
	Tier1Ms    float64           `json:"tier1_ms"`
	Tier2Ms    float64           `json:"tier2_ms"`
	TotalMs    float64           `json:"total_ms"`
	LSPDocs    map[string]string `json:"lsp_docs"`
	Tier1Trace []transpile.Trace `json:"tier1_traces"`
	Tier2Trace []transpile.Trace `json:"tier2_traces"`
	WantSubs   []string          `json:"want_subs,omitempty"`
}

// TestGenerateHTMLDashboard runs the 100-case real-world GitHub suite on
// coba:68m-ternary -> coba:1b and writes a self-contained Go-themed HTML
// test runner dashboard to reports/dashboard.html.
//
// Run with: GOLLM_DASHBOARD=1 go test -v -count=1 -run TestGenerateHTMLDashboard ./transpile
func TestGenerateHTMLDashboard(t *testing.T) {
	if os.Getenv("GOLLM_DASHBOARD") != "1" {
		t.Skip("set GOLLM_DASHBOARD=1 to generate reports/dashboard.html")
	}

	ctx := context.Background()

	tGopls := time.Now()
	goplsReady := false
	if cl, err := transpile.StartGopls(ctx, ".."); err == nil && cl != nil {
		goplsReady = true
		cl.Close()
	}
	goplsMs := float64(time.Since(tGopls).Microseconds()) / 1000.0

	cases := buildGitHubRealWorld100()
	report := dashboardReport{
		GeneratedAt:   time.Now().Format("2006-01-02 15:04:05 MST"),
		Tier1Model:    "coba:68m-ternary",
		Tier2Model:    "coba:1b",
		MinConfidence: 0.70,
		MinMargin:     0.40,
		GoplsReady:    goplsReady,
		GoplsInitMs:   goplsMs,
		TotalCases:    len(cases),
		Cases:         make([]dashboardCase, len(cases)),
	}

	os.Setenv("GOLLM_HTTP_MODEL", "coba:68m-ternary")
	_, _ = decision.Noul(ctx, "warmup", "warmup")

	caseLocks := make([]*transpile.Lockfile, len(cases))
	var escalated []int

	t1Start := time.Now()
	for i, tc := range cases {
		lf := transpile.NewLockfile()
		caseLocks[i] = lf
		cStart := time.Now()
		res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
			Model:         "coba:68m-ternary",
			Lockfile:      lf,
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		dtMs := float64(time.Since(cStart).Microseconds()) / 1000.0

		dc := dashboardCase{
			ID:        tc.id,
			Repo:      tc.repo,
			Source:    tc.source,
			SourceURL: tc.url,
			Name:      tc.name,
			InputCode: tc.src,
			Tier1Ms:   dtMs,
			TotalMs:   dtMs,
			LSPDocs:   make(map[string]string),
			WantSubs:  tc.wantSubs,
		}
		if res != nil {
			dc.Tier1Trace = res.Traces
			mergeDocs(dc.LSPDocs, res.Traces)
		}

		if err != nil {
			dc.ErrorText = err.Error()
			escalated = append(escalated, i)
			report.Cases[i] = dc
			continue
		}

		dc.OutputCode = string(res.GoSource)
		if matchesAll(dc.OutputCode, tc.wantSubs) {
			dc.Status = "PASS_T1"
			report.PassedT1++
		} else {
			dc.Status = "WRONG"
			report.Wrong++
		}
		report.Cases[i] = dc
	}
	report.Tier1TimeMs = float64(time.Since(t1Start).Microseconds()) / 1000.0

	if len(escalated) > 0 {
		os.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
		_, _ = decision.Noul(ctx, "warmup", "warmup")

		t2Start := time.Now()
		for _, idx := range escalated {
			tc := cases[idx]
			cStart := time.Now()
			res, err := transpile.File(ctx, fmt.Sprintf("gh%d.gollm", tc.id), []byte(tc.src), transpile.Options{
				Model:         "coba:1b",
				Lockfile:      caseLocks[idx],
				MinConfidence: 0.70,
				MinMargin:     0.40,
			})
			dtMs := float64(time.Since(cStart).Microseconds()) / 1000.0

			dc := &report.Cases[idx]
			dc.Tier2Ms = dtMs
			dc.TotalMs = dc.Tier1Ms + dtMs
			if res != nil {
				dc.Tier2Trace = res.Traces
				mergeDocs(dc.LSPDocs, res.Traces)
			}

			if err != nil {
				dc.Status = "FAIL_CLOSED"
				dc.ErrorText = err.Error()
				report.FailClosed++
				continue
			}

			dc.ErrorText = ""
			dc.OutputCode = string(res.GoSource)
			if matchesAll(dc.OutputCode, tc.wantSubs) {
				dc.Status = "PASS_T2"
				report.PassedT2++
			} else {
				dc.Status = "WRONG"
				report.Wrong++
			}
		}
		report.Tier2TimeMs = float64(time.Since(t2Start).Microseconds()) / 1000.0
	}
	report.TotalTimeMs = report.Tier1TimeMs + report.Tier2TimeMs

	dataJSON, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	safeJSON := strings.ReplaceAll(string(dataJSON), "</", "<\\/")

	outDir := filepath.Join("..", "reports")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir reports: %v", err)
	}
	outPath := filepath.Join(outDir, "dashboard.html")
	html := strings.Replace(dashboardHTMLTemplate, "__REPORT_DATA__", safeJSON, 1)
	if err := os.WriteFile(outPath, []byte(html), 0o644); err != nil {
		t.Fatalf("write dashboard.html: %v", err)
	}
	t.Logf("Generated %s (%d bytes) — T1=%d T2=%d FailClosed=%d Wrong=%d Total=%.1fms",
		outPath, len(html), report.PassedT1, report.PassedT2, report.FailClosed, report.Wrong, report.TotalTimeMs)
}

func mergeDocs(dst map[string]string, traces []transpile.Trace) {
	for _, tr := range traces {
		for k, v := range tr.LSPDocs {
			dst[k] = v
		}
	}
}

func matchesAll(got string, wants []string) bool {
	gotNorm := collapseTestWS(got)
	for _, w := range wants {
		if !strings.Contains(gotNorm, collapseTestWS(w)) {
			return false
		}
	}
	return true
}
