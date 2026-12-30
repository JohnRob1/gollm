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

func TestRequestDeterministicTagsAndExecution(t *testing.T) {
	src := []byte(`//go:build gollm

package api

import (
	"net/http"
	"gollm/decide"
)

type GetOrdersReq struct {
	TenantID  string ` + "`path:\"tenant_id\"`" + `
	Limit     int    ` + "`query:\"limit\"`" + `
	DryRun    bool   ` + "`query:\"dry_run\"`" + `
	RequestID string ` + "`header:\"X-Request-Id\"`" + `
	Note      string ` + "`json:\"note\"`" + `
	Source    string
}

func ParseOrders(r *http.Request) (GetOrdersReq, error) {
	return decide.Request[GetOrdersReq](r, "POST /tenants/{tenant_id}/orders", GetOrdersReq{
		Source: "http",
	})
}`)

	res, err := transpile.File(context.Background(), "orders.go", src, transpile.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	for _, want := range []string{
		`//go:build !gollm`,
		`json.NewDecoder(r.Body).Decode`,
		`r.PathValue("tenant_id")`,
		`r.URL.Query().Get("limit")`,
		`strconv.Atoi`,
		`r.URL.Query().Get("dry_run")`,
		`strconv.ParseBool`,
		`r.Header.Get("X-Request-Id")`,
		`Source = "http"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
	if strings.Contains(got, "gollm/decide") || strings.Contains(got, "decide.Request") {
		t.Fatalf("expected decide marker to be stripped:\n%s", got)
	}

	// Execute generated Go in a temp module with httptest.NewRequest under -race.
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module example.com/reqtest\n\ngo 1.24\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tmp, "orders_gollm.go"), res.GoSource, 0o644)
	testSrc := `package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	r := httptest.NewRequest("POST", "/tenants/acme/orders?limit=25&dry_run=true", strings.NewReader(` + "`{\"note\":\"rush\"}`" + `))
	r.SetPathValue("tenant_id", "acme")
	r.Header.Set("X-Request-Id", "req-9")
	got, err := ParseOrders(r)
	if err != nil {
		t.Fatalf("ParseOrders error: %v", err)
	}
	if got.TenantID != "acme" || got.Limit != 25 || !got.DryRun || got.RequestID != "req-9" || got.Note != "rush" || got.Source != "http" {
		t.Fatalf("unexpected parsed req: %+v", got)
	}
	bad := httptest.NewRequest("POST", "/tenants/acme/orders?limit=nope", strings.NewReader("{}"))
	if _, err := ParseOrders(bad); err == nil {
		t.Fatal("expected parse error for limit=nope")
	}
}`
	_ = os.WriteFile(filepath.Join(tmp, "orders_test.go"), []byte(testSrc), 0o644)

	cmd := exec.Command("/home/johnrob/.local/share/gollm-toolchain/go/bin/go", "test", "-race", "-count=1", ".")
	cmd.Dir = tmp
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated code test failed: %v\n%s\n--- emitted ---\n%s", err, out, got)
	}
}

func TestRequestAssignFormAndCOBA(t *testing.T) {
	src := []byte(`package api

import (
	"net/http"
	"gollm/decide"
)

type SearchReq struct {
	OrgID     string // URL path parameter for the organization
	QueryText string // URL query parameter for the search term
}

func Handle(r *http.Request) (SearchReq, error) {
	req, err := decide.Request[SearchReq](r, "GET /orgs/{org_id}/search")
	if err != nil {
		return SearchReq{}, err
	}
	return req, nil
}`)

	dec := &mockDecider{
		fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
			if strings.Contains(state, "OrgID") {
				return decision.ChoiceResult{Selected: "path:org_id", Confidence: 0.95}, nil
			}
			return decision.ChoiceResult{Selected: "query", Confidence: 0.95}, nil
		},
	}
	res, err := transpile.File(context.Background(), "search.go", src, transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dec.calls.Load() == 0 {
		t.Fatal("expected non-deterministic COBA call")
	}
	got := string(res.GoSource)
	for _, want := range []string{
		`r.PathValue("org_id")`,
		`r.URL.Query().Get("query_text")`,
		`req, err :=`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
}

func TestRequestZeroEvidenceAndBadSignatureFailClosed(t *testing.T) {
	noEv := []byte(`package api

import (
	"net/http"
	"gollm/decide"
)

type Bare struct {
	Foo string
}

func Handle(r *http.Request) (Bare, error) {
	return decide.Request[Bare](r, "GET /items/{id}")
}`)
	dec := &mockDecider{fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
		t.Fatal("should fail closed before calling model")
		return decision.ChoiceResult{}, nil
	}}
	if _, err := transpile.File(context.Background(), "bare.go", noEv, transpile.Options{Decider: dec}); err == nil || !strings.Contains(err.Error(), "no evidence") {
		t.Fatalf("expected zero-evidence fail-closed, got: %v", err)
	}

	badRoute := []byte(`package api

import (
	"net/http"
	"gollm/decide"
)

type Req struct{ ID string }

func Handle(r *http.Request, route string) (Req, error) {
	return decide.Request[Req](r, route)
}`)
	if _, err := transpile.File(context.Background(), "bad.go", badRoute, transpile.Options{Decider: dec}); err == nil || !strings.Contains(err.Error(), "string literal") {
		t.Fatalf("expected non-literal route fail-closed, got: %v", err)
	}
}
