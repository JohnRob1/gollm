package transpile_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

type mockDecider struct {
	calls atomic.Int32
	fn    func(state, instructions string, options []decision.Option) (decision.ChoiceResult, error)
}

func (m *mockDecider) Choice(_ context.Context, state, instructions string, options ...decision.Option) (decision.ChoiceResult, error) {
	m.calls.Add(1)
	return m.fn(state, instructions, options)
}

func TestSemanticTypesZeroModelCalls(t *testing.T) {
	dec := &mockDecider{
		fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			t.Fatal("model should not be called when semantic types narrow to 1 candidate")
			return decision.ChoiceResult{}, nil
		},
	}

	src := []byte(`package sample

import "gollm/decide"

type CommitID string
type WebURL string

type Tree struct {
	SHA CommitID
	URL WebURL
}

type Commit struct {
	SHA     *CommitID
	HTMLURL *WebURL
}

type CommitBody struct {
	Message string
	Tree    *CommitID
	Parents []CommitID
}

func Assemble(msg string, tree Tree, parents []*Commit) CommitBody {
	return CommitBody{
		Message: msg,
		Tree:    decide.From[*CommitID](tree),
		Parents: decide.From[[]CommitID](parents),
	}
}`)

	res, err := transpile.File(context.Background(), "sample.go", src, transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dec.calls.Load() != 0 {
		t.Fatalf("expected 0 model calls, got %d", dec.calls.Load())
	}
	got := string(res.GoSource)
	if !strings.Contains(got, "tree.SHA") || !strings.Contains(got, "*item.SHA") || !strings.Contains(got, "if parents != nil") {
		t.Fatalf("unexpected emitted Go:\n%s", got)
	}
}

func TestRecursiveThreeHopAndAdaptWithLockfile(t *testing.T) {
	dec := &mockDecider{
		fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			for _, o := range options {
				if o.Label == "Customer.Contact.MailAddr" {
					return decision.ChoiceResult{Selected: o.Label, Confidence: 0.92}, nil
				}
			}
			t.Fatalf("expected Customer.Contact.MailAddr in %+v (state=%s)", options, state)
			return decision.ChoiceResult{}, nil
		},
	}

	src := []byte(`package billing

import "gollm/decide"

type ContactInfo struct {
	Phone    string
	Street   string
	MailAddr string // contact email address
}

type Customer struct {
	CustomerID string
	Tier       string
	Contact    ContactInfo
}

type Order struct {
	OrderID  string
	Subtotal int
	Tax      int
	Discount int
	Customer Customer
}

type InvoiceDTO struct {
	OrderID string
	Email   string
	Total   int
}

func BuildInvoice(order Order) InvoiceDTO {
	return decide.From[InvoiceDTO](order, InvoiceDTO{
		Total: order.Subtotal + order.Tax - order.Discount,
	})
}`)

	lf := transpile.NewLockfile()
	res, err := transpile.File(context.Background(), "invoice.go", src, transpile.Options{
		Decider:  dec,
		Lockfile: lf,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Go flattens all reachable leaf paths deterministically -> only 1 Choice (2 calls: fwd + rev)!
	if dec.calls.Load() != 2 {
		t.Fatalf("expected 2 model calls (1 leaf-path Choice * fwd/rev), got %d", dec.calls.Load())
	}
	got := string(res.GoSource)
	if !strings.Contains(got, "Email:   order.Customer.Contact.MailAddr") && !strings.Contains(got, "Email: order.Customer.Contact.MailAddr") {
		t.Fatalf("missing 3-hop emitted chain:\n%s", got)
	}
	if !strings.Contains(got, "OrderID:      order.OrderID") && !strings.Contains(got, "OrderID: order.OrderID") {
		t.Fatalf("missing deterministic OrderID assignment:\n%s", got)
	}
	if !strings.Contains(got, "Total:        order.Subtotal + order.Tax - order.Discount") &&
		!strings.Contains(got, "Total: order.Subtotal + order.Tax - order.Discount") {
		t.Fatalf("missing business logic override:\n%s", got)
	}

	// Frozen replay using lockfile must make 0 model calls and produce identical Go.
	dec2 := &mockDecider{
		fn: func(string, string, []decision.Option) (decision.ChoiceResult, error) {
			t.Fatal("frozen mode must never call model")
			return decision.ChoiceResult{}, nil
		},
	}
	resFrozen, err := transpile.File(context.Background(), "invoice.go", src, transpile.Options{
		Decider:  dec2,
		Lockfile: lf,
		Frozen:   true,
	})
	if err != nil {
		t.Fatalf("frozen replay failed: %v", err)
	}
	if string(resFrozen.GoSource) != got {
		t.Fatalf("frozen output differs from original")
	}
}

func TestAmbiguousFailsClosed(t *testing.T) {
	dec := &mockDecider{
		fn: func(_ string, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			return decision.ChoiceResult{Selected: options[0].Label, Confidence: 0.45}, nil
		},
	}

	src := []byte(`package notice

import "gollm/decide"

type Account struct {
	BillingEmail  string // invoice recipient email
	ShippingEmail string // shipment notice email
}

type Notice struct {
	Email string
}

func MakeNotice(acc Account) Notice {
	return Notice{
		Email: decide.From[string](acc),
	}
}`)

	_, err := transpile.File(context.Background(), "notice.go", src, transpile.Options{Decider: dec})
	if err == nil || !strings.Contains(err.Error(), "ambiguous projection") {
		t.Fatalf("expected ambiguous projection compile error, got: %v", err)
	}
}

func TestTop2MarginRejectsLargeStructCoinFlip(t *testing.T) {
	// Simulates k=15 where normalized Confidence is 0.56 >= 0.55, but p1-p2 is only 0.18 < 0.40!
	dec := &mockDecider{
		fn: func(_ string, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			probs := make([]decision.OptionProbability, len(options))
			for i, o := range options {
				p := decision.Probability(0.0)
				if o.Label == "BillingEmail" {
					p = 0.59
				} else if o.Label == "ShippingEmail" {
					p = 0.41
				}
				probs[i] = decision.OptionProbability{Label: o.Label, Probability: p}
			}
			return decision.ChoiceResult{
				Selected:      "BillingEmail",
				Confidence:    0.56,
				Probabilities: probs,
			}, nil
		},
	}

	src := []byte(`package notice

import "gollm/decide"

type Account15 struct {
	F1, F2, F3, F4, F5, F6, F7, F8, F9, F10, F11, F12, F13 string
	BillingEmail                                           string // billing contact email
	ShippingEmail                                          string // shipping contact email
}

type Notice struct {
	Email string
}

func MakeNotice(acc Account15) Notice {
	return Notice{Email: decide.From[string](acc)}
}`)

	_, err := transpile.File(context.Background(), "big.go", src, transpile.Options{Decider: dec})
	if err == nil || !strings.Contains(err.Error(), "ambiguous projection") {
		t.Fatalf("expected top-2 margin gate to reject 15-field coin flip, got: %v", err)
	}
}

func TestTwoTierBatchedEscalation(t *testing.T) {
	t1 := &mockDecider{
		fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			if strings.Contains(state, "signature") {
				return decision.ChoiceResult{Selected: "XHubSignature", Confidence: 0.95}, nil
			}
			// Escalate severity to Tier 2.
			return decision.ChoiceResult{Selected: options[0].Label, Confidence: 0.30}, nil
		},
	}
	t2 := &mockDecider{
		fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			if strings.Contains(state, "signature") {
				t.Fatal("Tier 2 should not be called for fields already resolved by Tier 1")
			}
			return decision.ChoiceResult{Selected: "LogLevel", Confidence: 0.94}, nil
		},
	}

	f1 := []byte(`package a

import "gollm/decide"

type Headers struct {
	UserAgent     string // client user-agent header
	XHubSignature string // HMAC webhook signature header
}
type Webhook struct{ Signature string }

func f(h Headers) Webhook { return Webhook{Signature: decide.From[string](h)} }`)
	f2 := []byte(`package b

import "gollm/decide"

type LogEvent struct {
	Message  string // human-readable log message
	Host     string // source hostname
	LogLevel string // severity level (info/warn/error)
}
type Alert struct{ Severity string }

func g(e LogEvent) Alert { return Alert{Severity: decide.From[string](e)} }`)

	results, err := transpile.Files(context.Background(), []transpile.InputFile{
		{Filename: "a.go", Source: f1},
		{Filename: "b.go", Source: f2},
	}, transpile.Options{
		Decider:         t1,
		FallbackDecider: t2,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(results[0].GoSource), "h.XHubSignature") {
		t.Fatalf("missing Tier 1 output: %s", results[0].GoSource)
	}
	if !strings.Contains(string(results[1].GoSource), "e.LogLevel") {
		t.Fatalf("missing Tier 2 output: %s", results[1].GoSource)
	}
	// Tier 1 ran both files (4 calls), Tier 2 ran ONLY b.go (2 calls).
	if t1.calls.Load() != 4 || t2.calls.Load() != 2 {
		t.Fatalf("unexpected call counts: t1=%d t2=%d", t1.calls.Load(), t2.calls.Load())
	}
}

func TestComposedSliceAdaptAndMapIndex(t *testing.T) {
	dec := &mockDecider{
		fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
			pick := func(want string) decision.ChoiceResult {
				for _, o := range options {
					if o.Label == want {
						return decision.ChoiceResult{Selected: o.Label, Confidence: 0.95}
					}
				}
				t.Fatalf("expected %q in %+v (state=%s)", want, options, state)
				return decision.ChoiceResult{}
			}
			switch {
			case strings.Contains(state, "contact email"):
				return pick("Customer.Contact.PrimaryEmail"), nil
			case strings.Contains(state, "email"):
				for _, o := range options {
					if o.Label == "EmailAddr" || o.Label == "ContactEmail" {
						return decision.ChoiceResult{Selected: o.Label, Confidence: 0.95}, nil
					}
				}
			case strings.Contains(state, "user id"):
				return pick("UserID"), nil
			case strings.Contains(state, "name"):
				return pick("DisplayName"), nil
			}
			t.Fatalf("unexpected state: %s (opts=%+v)", state, options)
			return decision.ChoiceResult{}, nil
		},
	}

	src := []byte(`package dash

import "gollm/decide"

type UserRow struct {
	UserID       string // unique user identifier
	EmailAddr    string // user email address
	DisplayName  string // user display name
	PasswordHash string // salted password hash
}
type UserDTO struct {
	ID, Email, Name string
}
type Contact struct {
	Phone        string // contact phone number
	Street       string // street address
	PrimaryEmail string // primary contact email
}
type Customer struct {
	CustomerID, Tier string
	Contact          Contact
}
type Order struct {
	OrderID                 string
	Subtotal, Tax, Discount int
	Customer                Customer
}
type OrderSummary struct {
	OrderID      string // unique order identifier
	ContactEmail string // customer contact email
	Total        int    // net order total
}
type DashboardResponse struct {
	UsersByEmail map[string]UserDTO
	OrderByEmail map[string]OrderSummary
	RecentOrders []OrderSummary
}

func BuildDashboard(rows []UserRow, orders []Order) DashboardResponse {
	recent := decide.Slice[OrderSummary](orders, func(item Order) OrderSummary {

		return OrderSummary{
			Total: item.Subtotal + item.Tax - item.Discount,
		}
	})
	return DashboardResponse{
		UsersByEmail: decide.From[map[string]UserDTO](rows),
		OrderByEmail: decide.From[map[string]OrderSummary](recent),
		RecentOrders: recent,
	}
}`)

	res, err := transpile.File(context.Background(), "dash.go", src, transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	for _, want := range []string{
		"make([]OrderSummary, len(orders))",
		"item.Customer.Contact.PrimaryEmail",
		"item.Subtotal + item.Tax - item.Discount",
		"make(map[string]UserDTO, len(rows))",
		"[item.EmailAddr] = UserDTO{",
		"make(map[string]OrderSummary, len(recent))",
		"[item.ContactEmail] = item",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
}
