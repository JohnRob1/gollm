package transpile_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

func TestGatherReturnFormAndTwoStageResolution(t *testing.T) {
	src := `//go:build gollm

package portal

import (
	"context"
	"gollm/decide"
)

// Req carries caller identifiers for loading a user dashboard.
type Req struct {
	// AccountID is the unique identifier for the user account.
	AccountID string ` + "`json:\"account_id\"`" + `
	// WorkspaceID is the tenant workspace identifier.
	WorkspaceID string ` + "`json:\"workspace_id\"`" + `
}

type Profile struct {
	// Bio is the user's short public biography.
	Bio string ` + "`json:\"bio\"`" + `
	// Avatar is the HTTPS URL of the profile picture.
	Avatar string ` + "`json:\"avatar\"`" + `
}

type Billing struct {
	Plan     string ` + "`json:\"plan\"`" + `
	PastDue  bool   ` + "`json:\"past_due\"`" + `
}

type Dashboard struct {
	AccountID   string
	Summary     string // user biography text
	Avatar      string
	Plan        string
	PastDue     bool
	GeneratedBy string
}

// fetchProfile loads the public profile for an account ID.
func fetchProfile(ctx context.Context, acct string) (Profile, error) {
	return Profile{Bio: "hi " + acct, Avatar: "https://img/" + acct}, nil
}

// fetchBilling loads the subscription billing state for a workspace ID.
func fetchBilling(ctx context.Context, ws string) (Billing, error) {
	return Billing{Plan: "pro:" + ws, PastDue: false}, nil
}

func LoadDashboard(ctx context.Context, req Req) (Dashboard, error) {
	return decide.Fetch[Dashboard](ctx, req, fetchProfile, fetchBilling, Dashboard{
		GeneratedBy: "portal-v2",
	})
}
`

	dec := &mockDecider{
		fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			s := strings.ToLower(state)
			switch {
			case strings.Contains(s, "fetchprofile") && strings.Contains(s, "acct"):
				return decision.ChoiceResult{Selected: "req.AccountID", Confidence: 0.96}, nil
			case strings.Contains(s, "fetchbilling") && strings.Contains(s, "ws"):
				return decision.ChoiceResult{Selected: "req.WorkspaceID", Confidence: 0.96}, nil
			case strings.Contains(s, "summary"):
				return decision.ChoiceResult{Selected: "fetchProfile.Bio", Confidence: 0.95}, nil
			default:
				t.Fatalf("unexpected Choice prompt: state=%q opts=%+v", state, options)
				return decision.ChoiceResult{}, nil
			}
		},
	}

	res, err := transpile.File(context.Background(), "portal.go", []byte(src), transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("transpile failed: %v", err)
	}
	if dec.calls.Load() == 0 {
		t.Fatalf("expected non-zero model calls for ambiguous param/field binding")
	}

	got := string(res.GoSource)
	for _, want := range []string{
		"//go:build !gollm",
		`"sync"`,
		`"fmt"`,
		`"context"`,
		"context.WithCancel(ctx)",
		"sync.Once",
		"sync.WaitGroup",
		"_g1In0 := req.AccountID",
		"_g1In1 := req.WorkspaceID",
		"_g1Res0 = _v",
		"_g1Res1 = _v",
		"_g1WG.Wait()",
		`AccountID: req.AccountID`,
		`Summary: _g1Res0.Bio`,
		`Avatar: _g1Res0.Avatar`,
		`Plan: _g1Res1.Plan`,
		`PastDue: _g1Res1.PastDue`,
		`GeneratedBy: "portal-v2"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{
		"gollm/decide",
		"decide.Fetch",
		"errgroup",
	} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("unexpected %q in emitted Go:\n%s", unwanted, got)
		}
	}
}

func TestGatherAssignFormAndReassign(t *testing.T) {
	src := `package svc

import (
	"context"
	"gollm/decide"
)

type Query struct {
	UserID string
}

type Profile struct {
	DisplayName string
}

type Stats struct {
	Score int
}

type View struct {
	UserID      string
	DisplayName string
	Score       int
}

func getProfile(ctx context.Context, userID string) (*Profile, error) {
	return &Profile{DisplayName: userID}, nil
}

func getStats(ctx context.Context, userID string) (Stats, error) {
	return Stats{Score: 42}, nil
}

func RenderName(ctx context.Context, q Query) string {
	view, err := decide.Fetch[View](ctx, q, getProfile, getStats)
	if err != nil {
		return "err:" + err.Error()
	}
	view, err = decide.Fetch[View](ctx, q, getProfile, getStats)
	if err != nil {
		return "err2:" + err.Error()
	}
	return view.DisplayName
}
`

	dec := &mockDecider{
		fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
			t.Fatalf("expected pure Tier 0 deterministic resolution, got call: %s", state)
			return decision.ChoiceResult{}, nil
		},
	}

	res, err := transpile.File(context.Background(), "svc.go", []byte(src), transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("transpile failed: %v", err)
	}
	got := string(res.GoSource)
	for _, want := range []string{
		"if _g1Err == nil && _g1Res0 == nil",
		"if _g2Err == nil && _g2Res0 == nil",
		`fmt.Errorf("getProfile: returned nil")`,
		"view, err := _g1Out, _g1Err",
		"view, err = _g2Out, _g2Err",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
	// Verify no duplicate imports were added across two Gather sites.
	if strings.Count(got, `"sync"`) != 1 || strings.Count(got, `"fmt"`) != 1 || strings.Count(got, `"context"`) != 1 {
		t.Fatalf("expected each stdlib import exactly once:\n%s", got)
	}
}

func TestGatherPointerCopyNoSpuriousNilCheck(t *testing.T) {
	src := `package ptrcopy

import (
	"context"
	"gollm/decide"
)

type Req struct{ ID string }
type Profile struct{ Name string }
type Result struct {
	ID      string
	Profile *Profile
}

func fetchProfile(ctx context.Context, id string) (*Profile, error) {
	return &Profile{Name: id}, nil
}

func Load(ctx context.Context, req Req) (Result, error) {
	return decide.Fetch[Result](ctx, req, fetchProfile)
}
`
	res, err := transpile.File(context.Background(), "ptrcopy.go", []byte(src), transpile.Options{})
	if err != nil {
		t.Fatalf("transpile failed: %v", err)
	}
	got := string(res.GoSource)
	if strings.Contains(got, "returned nil") {
		t.Fatalf("did not expect nil-check when *Profile is copied as pointer without dereferencing:\n%s", got)
	}
	if !strings.Contains(got, "Profile: _g1Res0") {
		t.Fatalf("expected direct pointer copy Profile: _g1Res0:\n%s", got)
	}
}

func TestGatherBadSignatureFailClosed(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		wantErr string
	}{
		{
			name: "missing context param",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func bad(id string) (string, error) { return id, nil }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, bad) }`,
			wantErr: "context.Context",
		},
		{
			name: "wrong first param type",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func bad(id string, extra int) (string, error) { return id, nil }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, bad) }`,
			wantErr: "context.Context",
		},
		{
			name: "single return value",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func bad(ctx context.Context, id string) string { return id }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, bad) }`,
			wantErr: "return (T, error)",
		},
		{
			name: "second return not error",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func bad(ctx context.Context, id string) (string, int) { return id, 0 }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, bad) }`,
			wantErr: "return (T, error)",
		},
		{
			name: "non-func argument",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, 123) }`,
			wantErr: "must be a function",
		},
		{
			name: "variadic fetcher",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func bad(ctx context.Context, ids ...string) (string, error) { return "", nil }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, bad) }`,
			wantErr: "variadic",
		},
		{
			name: "non-struct Dst",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
func ok(ctx context.Context, id string) (string, error) { return id, nil }
func F(ctx context.Context, r Req) (string, error) { return decide.Fetch[string](ctx, r, ok) }`,
			wantErr: "must be a struct",
		},
		{
			name: "no fetchers",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](ctx, r, Dst{ID: r.ID}) }`,
			wantErr: "at least one fetcher",
		},
		{
			name: "first arg not context",
			src: `package p
import ("context"; "gollm/decide")
type Req struct{ ID string }
type Dst struct{ ID string; Name string }
func ok(ctx context.Context, id string) (string, error) { return id, nil }
func F(ctx context.Context, r Req) (Dst, error) { return decide.Fetch[Dst](r, r, ok) }`,
			wantErr: "does not implement context.Context",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := transpile.File(context.Background(), "bad.go", []byte(tc.src), transpile.Options{})
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got: %v", tc.wantErr, err)
			}
		})
	}
}

func TestGatherZeroEvidenceFailClosed(t *testing.T) {
	t.Run("Stage A param binding", func(t *testing.T) {
		src := `package zeroa
import (
	"context"
	"gollm/decide"
)
type Req struct {
	Alpha string
	Beta  string
}
type Dst struct {
	Value string
}
func fetch(ctx context.Context, target string) (string, error) { return target, nil }
func Run(ctx context.Context, req Req) (Dst, error) {
	return decide.Fetch[Dst](ctx, req, fetch)
}
`
		dec := &mockDecider{fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			t.Fatal("model must not be called when zero evidence exists")
			return decision.ChoiceResult{}, nil
		}}
		_, err := transpile.File(context.Background(), "zeroa.go", []byte(src), transpile.Options{Decider: dec})
		if err == nil || !strings.Contains(err.Error(), "no evidence") {
			t.Fatalf("expected zero-evidence fail-closed error, got: %v", err)
		}
		if dec.calls.Load() != 0 {
			t.Fatalf("expected 0 model calls, got %d", dec.calls.Load())
		}
	})

	t.Run("Stage B hydration", func(t *testing.T) {
		src := `package zerob
import (
	"context"
	"gollm/decide"
)
type Req struct {
	ID string
}
type Dst struct {
	Label string
}
func fetchOne(ctx context.Context, id string) (string, error) { return id, nil }
func fetchTwo(ctx context.Context, id string) (string, error) { return id, nil }
func Run(ctx context.Context, req Req) (Dst, error) {
	return decide.Fetch[Dst](ctx, req, fetchOne, fetchTwo)
}
`
		dec := &mockDecider{fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			t.Fatal("model must not be called when zero evidence exists")
			return decision.ChoiceResult{}, nil
		}}
		_, err := transpile.File(context.Background(), "zerob.go", []byte(src), transpile.Options{Decider: dec})
		if err == nil || !strings.Contains(err.Error(), "no evidence") {
			t.Fatalf("expected zero-evidence fail-closed error, got: %v", err)
		}
		if dec.calls.Load() != 0 {
			t.Fatalf("expected 0 model calls, got %d", dec.calls.Load())
		}
	})
}

func TestGatherGeneratedCodeRaceFreeExecution(t *testing.T) {
	src := `package racecheck

import (
	"context"
	"errors"
	"gollm/decide"
)

type Req struct {
	UserID   string
	FailMode string
}

type Profile struct {
	DisplayName string
}

type Orders struct {
	Count int
}

type Page struct {
	UserID      string
	DisplayName string
	Count       int
}

func fetchProfile(ctx context.Context, userID, failMode string) (*Profile, error) {
	if failMode == "nil" {
		return nil, nil
	}
	if failMode == "err" {
		return nil, errors.New("profile boom")
	}
	return &Profile{DisplayName: "user:" + userID}, nil
}

func fetchOrders(ctx context.Context, userID string) (Orders, error) {
	return Orders{Count: len(userID)}, nil
}

func LoadReturn(ctx context.Context, req Req) (Page, error) {
	return decide.Fetch[Page](ctx, req, fetchProfile, fetchOrders)
}

func LoadAssign(ctx context.Context, req Req) (Page, error) {
	page, err := decide.Fetch[Page](ctx, req, fetchProfile, fetchOrders)
	if err != nil {
		return Page{}, err
	}
	return page, nil
}
`
	res, err := transpile.File(context.Background(), "racecheck.go", []byte(src), transpile.Options{})
	if err != nil {
		t.Fatalf("transpile failed: %v", err)
	}

	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module racecheck\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "racecheck.go"), res.GoSource, 0o644); err != nil {
		t.Fatal(err)
	}
	testSrc := `package racecheck

import (
	"context"
	"strings"
	"testing"
)

func TestRunGenerated(t *testing.T) {
	ctx := context.Background()
	for _, fn := range []struct {
		name string
		call func(context.Context, Req) (Page, error)
	}{
		{"return", LoadReturn},
		{"assign", LoadAssign},
	} {
		t.Run(fn.name, func(t *testing.T) {
			p, err := fn.call(ctx, Req{UserID: "alice"})
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if p.UserID != "alice" || p.DisplayName != "user:alice" || p.Count != 5 {
				t.Fatalf("unexpected page: %+v", p)
			}
			if _, err := fn.call(ctx, Req{UserID: "alice", FailMode: "err"}); err == nil || !strings.Contains(err.Error(), "profile boom") {
				t.Fatalf("expected wrapped error, got: %v", err)
			}
			if _, err := fn.call(ctx, Req{UserID: "alice", FailMode: "nil"}); err == nil || !strings.Contains(err.Error(), "returned nil") {
				t.Fatalf("expected nil-result error, got: %v", err)
			}
		})
	}
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "racecheck_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-race", "-count=1", ".")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated code failed `go test -race`: %v\n%s\n--- emitted ---\n%s", err, out, res.GoSource)
	}
}
