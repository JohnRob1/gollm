package transpile_test

import (
	"context"
	"encoding/json"
	"go/format"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

type mockTier3Generator struct {
	calls atomic.Int32
	reqs  []transpile.Tier3Request
	fn    func(ctx context.Context, req transpile.Tier3Request) (string, error)
}

func (m *mockTier3Generator) GenerateGo(ctx context.Context, req transpile.Tier3Request) (string, error) {
	m.calls.Add(1)
	m.reqs = append(m.reqs, req)
	return m.fn(ctx, req)
}

func ambiguousSrc() []byte {
	return []byte(`package billing

import "gollm/decide"

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: decide.From[string](c),
	}
}`)
}

func lowConfDecider(label string, conf decision.Probability) *mockDecider {
	return &mockDecider{
		fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			return decision.ChoiceResult{
				Selected:   label,
				Confidence: conf,
				Probabilities: []decision.OptionProbability{
					{Label: label, Probability: conf},
					{Label: "Other", Probability: 1 - conf},
				},
			}, nil
		},
	}
}

func TestTier3FallbackOnFailClosedProducesVerifiedGo(t *testing.T) {
	t1 := lowConfDecider("PrimaryEmail", 0.51)

	t3 := &mockTier3Generator{
		fn: func(_ context.Context, req transpile.Tier3Request) (string, error) {
			if !strings.Contains(req.UserPrompt, "ambiguous projection") {
				t.Fatalf("expected fail-closed diagnostic in user prompt, got:\n%s", req.UserPrompt)
			}
			if !strings.Contains(req.UserPrompt, "decide.From[string](c)") {
				t.Fatalf("expected decide source in user prompt, got:\n%s", req.UserPrompt)
			}
			// Omit the review marker intentionally to verify automatic injection.
			return `package billing

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: c.BillingEmail,
	}
}
`, nil
		},
	}

	res, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
		Decider:        t1,
		Tier3Generator: t3,
		Tier3Model:     "qwen3:8b",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if t3.calls.Load() != 1 {
		t.Fatalf("expected 1 Tier 3 call, got %d", t3.calls.Load())
	}

	got := string(res.GoSource)
	wantMarker := "// gollm:tier3-review (qwen3:8b): decision models failed closed; verify generated mapping"
	if !strings.Contains(got, wantMarker) {
		t.Fatalf("expected injected marker %q in output:\n%s", wantMarker, got)
	}
	if !strings.Contains(got, "Email: c.BillingEmail") {
		t.Fatalf("expected generated mapping in output:\n%s", got)
	}

	// Verify output is gofmt-clean.
	fmted, err := format.Source(res.GoSource)
	if err != nil {
		t.Fatalf("gofmt failed: %v", err)
	}
	if string(fmted) != got {
		t.Fatalf("output is not gofmt-formatted:\ngot:\n%s\nwant:\n%s", got, fmted)
	}

	// Verify Trace{Method: "tier3"} was recorded with prompt & selection metadata.
	var found bool
	for _, tr := range res.Traces {
		if tr.Method == "tier3" {
			found = true
			if tr.Selected != "verified" || tr.Model != "qwen3:8b" {
				t.Fatalf("unexpected tier3 trace: %+v", tr)
			}
			if tr.State == "" || tr.Instructions == "" {
				t.Fatalf("expected user/system prompts recorded in tier3 trace: %+v", tr)
			}
		}
	}
	if !found {
		t.Fatalf("missing tier3 trace in %+v", res.Traces)
	}
}

func TestTier3StripsThinkBlocksAndMarkdownFences(t *testing.T) {
	t1 := lowConfDecider("PrimaryEmail", 0.50)

	t3 := &mockTier3Generator{
		fn: func(_ context.Context, _ transpile.Tier3Request) (string, error) {
			return `<think>
Let me examine PrimaryEmail vs BillingEmail for an Invoice...
BillingEmail is more appropriate for Invoice.Email.
</think>
Here is the explicit Go file:
` + "```go\n" + `package billing

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

// gollm:tier3-review (qwen3:0.6b): decision models failed closed; verify generated mapping
func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: c.BillingEmail,
	}
}
` + "```\n", nil
		},
	}

	res, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
		Decider:        t1,
		Tier3Generator: t3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	if strings.Contains(got, "<think>") || strings.Contains(got, "```") {
		t.Fatalf("unexpected think tag or markdown fence in output:\n%s", got)
	}
	if !strings.Contains(got, "Email: c.BillingEmail") {
		t.Fatalf("missing expected mapping in output:\n%s", got)
	}
}

func TestTier3RejectsInvalidTypedOrUnloweredOutput(t *testing.T) {
	t1 := lowConfDecider("PrimaryEmail", 0.50)

	cases := []struct {
		name   string
		output string
	}{
		{
			name: "ill-typed go/types error",
			output: `package billing

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: 12345,
	}
}
`,
		},
		{
			name: "still contains unlowered from",
			output: `package billing

import "gollm/decide"

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: decide.From[string](c),
	}
}`,
		},
		{
			name: "still contains unresolved decide.From marker",
			output: `package billing

import "gollm/decide"

type Customer struct {
	PrimaryEmail string // default contact email
	BillingEmail string // invoice billing email
	CustomerID   string // unique customer id
}

type Invoice struct {
	ID    string
	Email string
}

func BuildInvoice(c Customer) Invoice {
	return Invoice{
		ID:    c.CustomerID,
		Email: decide.From[string](c),
	}
}
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t3 := &mockTier3Generator{
				fn: func(_ context.Context, _ transpile.Tier3Request) (string, error) {
					return tc.output, nil
				},
			}
			res, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
				Decider:        t1,
				Tier3Generator: t3,
			})
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			if !strings.Contains(err.Error(), "tier3 verification failed") {
				t.Fatalf("expected tier3 verification failed error, got: %v", err)
			}
			if res == nil || len(res.Traces) == 0 {
				t.Fatalf("expected traces on failed tier3 verification")
			}
			last := res.Traces[len(res.Traces)-1]
			if last.Method != "tier3" || last.Selected != "rejected" {
				t.Fatalf("expected rejected tier3 trace, got: %+v", last)
			}
		})
	}
}

func TestTier3NotCalledWhenTier1OrTier2Succeeds(t *testing.T) {
	t1 := &mockDecider{
		fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			return decision.ChoiceResult{
				Selected:   "BillingEmail",
				Confidence: 0.95,
				Probabilities: []decision.OptionProbability{
					{Label: "BillingEmail", Probability: 0.95},
					{Label: "PrimaryEmail", Probability: 0.05},
				},
			}, nil
		},
	}
	t3 := &mockTier3Generator{
		fn: func(_ context.Context, _ transpile.Tier3Request) (string, error) {
			t.Fatal("Tier 3 should not be called when Tier 1 succeeds")
			return "", nil
		},
	}

	res, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
		Decider:        t1,
		Tier3Generator: t3,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if t3.calls.Load() != 0 {
		t.Fatalf("expected 0 Tier 3 calls, got %d", t3.calls.Load())
	}
	if !strings.Contains(string(res.GoSource), "c.BillingEmail") {
		t.Fatalf("expected Tier 1 resolution, got:\n%s", res.GoSource)
	}
}

func TestChatTier3GeneratorPayloadAndAuth(t *testing.T) {
	var capturedAuth string
	var capturedBody map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		capturedAuth = r.Header.Get("Authorization")
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &capturedBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"content": "package billing\n\ntype Customer struct {\n\tPrimaryEmail string\n\tBillingEmail string\n\tCustomerID string\n}\n\ntype Invoice struct {\n\tID string\n\tEmail string\n}\n\n// gollm:tier3-review (qwen3:8b): decision models failed closed; verify generated mapping\nfunc BuildInvoice(c Customer) Invoice {\n\treturn Invoice{ID: c.CustomerID, Email: c.BillingEmail}\n}\n"
				}
			}]
		}`))
	}))
	defer srv.Close()

	t.Setenv("GOLLM_TIER3_API_KEY", "secret-key-123")

	t1 := lowConfDecider("PrimaryEmail", 0.50)
	res, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
		Decider:       t1,
		Tier3Model:    "qwen3:8b",
		Tier3Endpoint: srv.URL,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedAuth != "Bearer secret-key-123" {
		t.Fatalf("expected Bearer auth header, got %q", capturedAuth)
	}
	if capturedBody["model"] != "qwen3:8b" {
		t.Fatalf("expected model qwen3:8b, got %v", capturedBody["model"])
	}
	temp, ok := capturedBody["temperature"].(float64)
	if !ok || temp != 0 {
		t.Fatalf("expected temperature=0, got %v (%T)", capturedBody["temperature"], capturedBody["temperature"])
	}
	think, ok := capturedBody["think"].(bool)
	if !ok || think {
		t.Fatalf("expected think=false, got %v (%T)", capturedBody["think"], capturedBody["think"])
	}
	msgs, ok := capturedBody["messages"].([]any)
	if !ok || len(msgs) != 2 {
		t.Fatalf("expected 2 chat messages, got %v", capturedBody["messages"])
	}
	if !strings.Contains(string(res.GoSource), "c.BillingEmail") {
		t.Fatalf("unexpected output:\n%s", res.GoSource)
	}
}

func TestBatchedFilesEscalationTier1ToTier2ToTier3(t *testing.T) {
	// File A: Tier 1 succeeds.
	// File B: Tier 1 defers -> Tier 2 succeeds.
	// File C: Tier 1 defers -> Tier 2 fails closed -> Tier 3 generates verified Go.
	fileA := []byte(`package a

import "gollm/decide"

type Headers struct {
	UserAgent     string // client user-agent header
	XHubSignature string // HMAC webhook signature header
}
type Webhook struct{ Signature string }

func f(h Headers) Webhook { return Webhook{Signature: decide.From[string](h)} }`)
	fileB := []byte(`package b

import "gollm/decide"

type LogEvent struct {
	Message  string // human-readable log message
	Host     string // source hostname
	LogLevel string // severity level
}
type Alert struct{ Severity string }

func g(e LogEvent) Alert { return Alert{Severity: decide.From[string](e)} }`)
	fileC := []byte(`package c

import "gollm/decide"

type Account struct {
	PrimaryEmail  string // primary contact email
	RecoveryEmail string // fallback recovery email
	AccountID     string // account identifier
}
type Digest struct{ AccountID, Recipient string }

func h(a Account) Digest {
	return Digest{
		AccountID: decide.From[string](a),
		Recipient: decide.From[string](a),
	}
}`)

	t1 := &mockDecider{
		fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
			if strings.Contains(state, "signature") {
				return decision.ChoiceResult{
					Selected:   "XHubSignature",
					Confidence: 0.96,
					Probabilities: []decision.OptionProbability{
						{Label: "XHubSignature", Probability: 0.96},
						{Label: "UserAgent", Probability: 0.04},
					},
				}, nil
			}
			// Ambiguous on file B and file C -> deferred to Tier 2.
			return decision.ChoiceResult{
				Selected:   "Message",
				Confidence: 0.51,
				Probabilities: []decision.OptionProbability{
					{Label: "Message", Probability: 0.51},
					{Label: "LogLevel", Probability: 0.49},
				},
			}, nil
		},
	}

	t2 := &mockDecider{
		fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
			if strings.Contains(state, "signature") {
				t.Fatal("Tier 2 must not be called for File A already resolved by Tier 1")
			}
			if strings.Contains(state, "severity") {
				return decision.ChoiceResult{
					Selected:   "LogLevel",
					Confidence: 0.94,
					Probabilities: []decision.OptionProbability{
						{Label: "LogLevel", Probability: 0.94},
						{Label: "Message", Probability: 0.06},
					},
				}, nil
			}
			// File C stays ambiguous in Tier 2 -> fail closed -> escalate to Tier 3.
			return decision.ChoiceResult{
				Selected:   "PrimaryEmail",
				Confidence: 0.52,
				Probabilities: []decision.OptionProbability{
					{Label: "PrimaryEmail", Probability: 0.52},
					{Label: "RecoveryEmail", Probability: 0.48},
				},
			}, nil
		},
	}

	t3 := &mockTier3Generator{
		fn: func(_ context.Context, req transpile.Tier3Request) (string, error) {
			if req.Filename != "c.go" {
				t.Fatalf("Tier 3 should ONLY be called for c.go, got %s", req.Filename)
			}
			// AccountID -> AccountID was deterministically resolved before Recipient failed closed;
			// verify it is included in Already-resolved mappings.
			if !strings.Contains(req.UserPrompt, "Digest.AccountID") || !strings.Contains(req.UserPrompt, "-> AccountID") {
				t.Fatalf("expected deterministic Digest.AccountID -> AccountID in Tier 3 prompt:\n%s", req.UserPrompt)
			}
			return `package c
type Account struct { PrimaryEmail, RecoveryEmail, AccountID string }
type Digest struct { AccountID, Recipient string }
func h(a Account) Digest {
	return Digest{
		AccountID: a.AccountID,
		Recipient: a.PrimaryEmail,
	}
}
`, nil
		},
	}

	results, err := transpile.Files(context.Background(), []transpile.InputFile{
		{Filename: "a.go", Source: fileA},
		{Filename: "b.go", Source: fileB},
		{Filename: "c.go", Source: fileC},
	}, transpile.Options{
		Decider:         t1,
		FallbackDecider: t2,
		Tier3Generator:  t3,
		Tier3Model:      "qwen3:8b",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if t3.calls.Load() != 1 {
		t.Fatalf("expected exactly 1 Tier 3 call (only c.go), got %d", t3.calls.Load())
	}
	if !strings.Contains(string(results[0].GoSource), "h.XHubSignature") {
		t.Fatalf("missing File A Tier 1 output:\n%s", results[0].GoSource)
	}
	if !strings.Contains(string(results[1].GoSource), "e.LogLevel") {
		t.Fatalf("missing File B Tier 2 output:\n%s", results[1].GoSource)
	}
	gotC := string(results[2].GoSource)
	if !strings.Contains(gotC, "a.PrimaryEmail") || !strings.Contains(gotC, "// gollm:tier3-review (qwen3:8b):") {
		t.Fatalf("missing File C Tier 3 output or review marker:\n%s", gotC)
	}
}

func TestTier3DisabledInFrozenMode(t *testing.T) {
	t3 := &mockTier3Generator{
		fn: func(_ context.Context, _ transpile.Tier3Request) (string, error) {
			t.Fatal("Tier 3 must not be called in frozen mode")
			return "", nil
		},
	}

	_, err := transpile.File(context.Background(), "invoice.go", ambiguousSrc(), transpile.Options{
		Frozen:         true,
		Tier3Generator: t3,
	})
	if err == nil {
		t.Fatal("expected error in frozen mode without lockfile entry")
	}
	if t3.calls.Load() != 0 {
		t.Fatalf("expected 0 Tier 3 calls in frozen mode, got %d", t3.calls.Load())
	}
}
