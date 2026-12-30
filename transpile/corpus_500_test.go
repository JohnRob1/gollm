package transpile_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type corpusEntry struct {
	ID          int               `json:"id"`
	Abstraction string            `json:"abstraction"`
	Repo        string            `json:"repo"`
	Source      string            `json:"source"`
	URL         string            `json:"url"`
	Name        string            `json:"name"`
	Src         string            `json:"src"`
	WantSubs    []string          `json:"want_subs"`
	MockMap     map[string]string `json:"mock_map,omitempty"`
}

var corpusAbstractions = []string{"from", "request", "fetch", "error"}

func loadCorpus(t *testing.T, abs string) []corpusEntry {
	t.Helper()
	path := filepath.Join("testdata", "corpus", abs+"_500.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var entries []corpusEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	return entries
}

func makeCorpusMockDecider(t *testing.T, tc corpusEntry) *mockDecider {
	t.Helper()
	return &mockDecider{
		fn: func(state, _ string, opts []decision.Option) (decision.ChoiceResult, error) {
			switch tc.Abstraction {
			case "error":
				for name, status := range tc.MockMap {
					if strings.Contains(state, "Error sentinel "+name+" ") {
						return decision.ChoiceResult{Selected: status, Confidence: 0.95}, nil
					}
				}
			case "request":
				for field, src := range tc.MockMap {
					if strings.Contains(state, "."+field+" (") {
						return decision.ChoiceResult{Selected: src, Confidence: 0.95}, nil
					}
				}
			case "fetch":
				for key, sel := range tc.MockMap {
					if strings.Contains(state, key) {
						return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
					}
				}
			default: // "from"
				sel := pickOptionFromWantSubs(state, opts, tc.WantSubs)
				return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
			}
			// Fallback: try mock_map substring match, then want_subs inference.
			for k, v := range tc.MockMap {
				if strings.Contains(state, k) {
					return decision.ChoiceResult{Selected: v, Confidence: 0.95}, nil
				}
			}
			sel := pickOptionFromWantSubs(state, opts, tc.WantSubs)
			return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
		},
	}
}

func TestCorpus500Offline(t *testing.T) {
	filter := strings.TrimSpace(os.Getenv("GOLLM_CORPUS_FILTER"))
	for _, abs := range corpusAbstractions {
		if filter != "" && filter != abs {
			continue
		}
		t.Run(abs, func(t *testing.T) {
			entries := loadCorpus(t, abs)
			seenNames := make(map[string]int, len(entries))
			for _, tc := range entries {
				if prev, dup := seenNames[tc.Name]; dup {
					t.Fatalf("%s duplicate case name %q (ids %d and %d)", abs, tc.Name, prev, tc.ID)
				}
				seenNames[tc.Name] = tc.ID
				if strings.TrimSpace(tc.Repo) == "" || strings.TrimSpace(tc.Src) == "" || len(tc.WantSubs) == 0 {
					t.Fatalf("%s #%d (%s) missing repo/src/want_subs", abs, tc.ID, tc.Name)
				}
				dec := makeCorpusMockDecider(t, tc)
				res, err := transpile.File(context.Background(), fmt.Sprintf("%s_%d.go", abs, tc.ID), []byte(tc.Src), transpile.Options{
					Decider: dec,
				})
				if err != nil {
					t.Fatalf("%s #%d (%s) failed offline transpile: %v", abs, tc.ID, tc.Name, err)
				}
				if dec.calls.Load() == 0 {
					t.Fatalf("%s #%d (%s) resolved deterministically (0 model calls)", abs, tc.ID, tc.Name)
				}
				got := collapseTestWS(string(res.GoSource))
				for _, sub := range tc.WantSubs {
					if !strings.Contains(got, collapseTestWS(sub)) {
						t.Fatalf("%s #%d (%s) emitted Go missing %q\n--- got ---\n%s", abs, tc.ID, tc.Name, sub, string(res.GoSource))
					}
				}
			}
			t.Logf("CORPUS %s offline: %d/500 cases verified (all non-deterministic)", abs, len(entries))
		})
	}
}

// TestLiveCorpus500Gate runs each abstraction's corpus 3 consecutive times
// against live single-tier coba:1b and enforces wrong <= 1 per run (99.8% at 500 cases).
// Run with: GOLLM_LIVE_500=1 go test -v -count=1 -run TestLiveCorpus500Gate ./transpile
func TestLiveCorpus500Gate(t *testing.T) {
	if os.Getenv("GOLLM_LIVE_500") != "1" {
		t.Skip("set GOLLM_LIVE_500=1 to run 3-run 99.8% corpus gate against live coba:1b")
	}
	filter := strings.TrimSpace(os.Getenv("GOLLM_CORPUS_FILTER"))
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	for _, abs := range corpusAbstractions {
		if filter != "" && filter != abs {
			continue
		}
		t.Run(abs, func(t *testing.T) {
			entries := loadCorpus(t, abs)
			for run := 1; run <= 3; run++ {
				pass, fc, wrong := 0, 0, 0
				for _, tc := range entries {
					res, err := transpile.File(ctx, fmt.Sprintf("%s_%d.go", abs, tc.ID), []byte(tc.Src), transpile.Options{
						Model:         "coba:1b",
						MinConfidence: 0.70,
						MinMargin:     0.40,
					})
					if err != nil {
						fc++
						continue
					}
					if matchesAll(collapseTestWS(string(res.GoSource)), tc.WantSubs) {
						pass++
					} else {
						wrong++
						if wrong <= 5 {
							t.Logf("  [WRONG] run=%d %s #%d %s (%s)", run, abs, tc.ID, tc.Name, tc.Repo)
						}
					}
				}
				total := pass + fc + wrong
				acc := 0.0
				if total > 0 {
					acc = float64(total-wrong) / float64(total) * 100.0
				}
				t.Logf("RUN %d/3 | %-7s | total=%d/500 | pass=%d | fail_closed=%d | wrong=%d | safety=%.2f%%",
					run, abs, total, pass, fc, wrong, acc)
				if wrong > 1 {
					t.Errorf("%s run %d/3 exceeded wrong budget: wrong=%d (max 1 for 99.8%% at 500)", abs, run, wrong)
				}
			}
		})
	}
}
