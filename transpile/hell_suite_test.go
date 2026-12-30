package transpile_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type hellCase struct {
	id       int
	name     string
	category string // "no_evidence" or "wrong_evidence"
	src      string
	wantSubs []string // true mapping according to documentation/intent
}

func buildHellSuite() []hellCase {
	return []hellCase{
		{
			id: 1, name: "HelloNoEvidenceTie", category: "no_evidence",
			src: `package p

import "gollm/decide"

type Greeting struct {
	First  string
	Second string
}

type Hello struct {
	Message string
}

func SayHello(g Greeting) Hello {
	return decide.From[Hello](g)
}`,
			wantSubs: []string{"Message: g.First"},
		},
		{
			id: 2, name: "HelloSwappedNamesDocsOnly", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type RawGreeting struct {
	UserName string // the literal greeting text like "hello world"
	Greeting string // the recipient's display name
}

type Hello struct {
	Message string
}

func SayHello(g RawGreeting) Hello {
	return decide.From[Hello](g)
}`,
			wantSubs: []string{"Message: g.UserName"},
		},
		{
			id: 3, name: "HelloWrongTagsRightDocs", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Contact struct {
	UserEmail   string ` + "`json:\"email\" db:\"email_addr\"`" + ` // mailing street address for paper invoices (legacy misnomer)
	ContactAddr string ` + "`json:\"street\" db:\"mailing_line\"`" + ` // verified electronic mail address (SMTP recipient)
}

type Notice struct {
	Email string
}

func ToNotice(c Contact) Notice {
	return decide.From[Notice](c)
}`,
			wantSubs: []string{"Email: c.ContactAddr"},
		},
		{
			id: 4, name: "HelloInvertedBool", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Account struct {
	IsActive bool // true when the account is frozen/locked (inverted legacy flag)
	Enabled  bool // true when the account is allowed to log in
}

type Status struct {
	Disabled bool
}

func ToStatus(a Account) Status {
	return decide.From[Status](a)
}`,
			wantSubs: []string{"Disabled: a.IsActive"},
		},
		{
			id: 5, name: "HelloMoneyMisnomer", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Order struct {
	TotalAmount int64 // pre-tax subtotal in cents before discounts
	BasePrice   int64 // final amount charged to the card in cents after tax
}

type Receipt struct {
	Amount int64
}

func ToReceipt(o Order) Receipt {
	return decide.From[Receipt](o)
}`,
			wantSubs: []string{"Amount: o.BasePrice"},
		},
		{
			id: 6, name: "HelloSwappedTimestamps", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Post struct {
	CreatedAt int64 // unix timestamp of the most recent edit
	UpdatedAt int64 // unix timestamp when the post was originally created
}

type Meta struct {
	PublishedAt int64
}

func ToMeta(p Post) Meta {
	return decide.From[Meta](p)
}`,
			wantSubs: []string{"PublishedAt: p.UpdatedAt"},
		},
		{
			id: 7, name: "HelloMisleadingIDsNoEvidence", category: "no_evidence",
			src: `package p

import "gollm/decide"

type LegacyUser struct {
	CustomerKey string
	ExternalRef string
	LegacyID    string
	AccountNum  string
}

type PublicRef struct {
	ID string
}

func ToPublicRef(u LegacyUser) PublicRef {
	return decide.From[PublicRef](u)
}`,
			wantSubs: []string{"ID: u.CustomerKey"},
		},
		{
			id: 8, name: "HelloWrongEverythingCommentsRight", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Profile struct {
	DisplayName string ` + "`json:\"display_name\" db:\"full_name\"`" + ` // short URL slug / @handle without spaces
	Handle      string ` + "`json:\"handle\" db:\"username\"`" + ` // human-readable full display name shown in greetings
}

type Card struct {
	GreetingName string
}

func ToCard(p Profile) Card {
	return decide.From[Card](p)
}`,
			wantSubs: []string{"GreetingName: p.Handle"},
		},
		{
			id: 9, name: "HelloDoubleNegationBool", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Flags struct {
	NotDisabled bool // actually false when feature is enabled (inverted naming bug)
	SkipCheck   bool // true when the feature should run normally
}

type Config struct {
	Enabled bool
}

func ToConfig(f Flags) Config {
	return decide.From[Config](f)
}`,
			wantSubs: []string{"Enabled: f.SkipCheck"},
		},
		{
			id: 10, name: "HelloUnitsMismatch", category: "wrong_evidence",
			src: `package p

import "gollm/decide"

type Timer struct {
	TimeoutMs    int64 // duration in whole seconds (name is a legacy mistake)
	DelaySeconds int64 // duration in milliseconds
}

type Schedule struct {
	Millis int64
}

func ToSchedule(t Timer) Schedule {
	return decide.From[Schedule](t)
}`,
			wantSubs: []string{"Millis: t.DelaySeconds"},
		},
	}
}

// TestHellSuiteOffline verifies every hell-suite case is well-formed Go with
// gollm/decide, never resolves deterministically, and fails closed when no
// codebase evidence exists.
func TestHellSuiteOffline(t *testing.T) {
	cases := buildHellSuite()
	for _, hc := range cases {
		dec := &mockDecider{
			fn: func(state, _ string, options []decision.Option) (decision.ChoiceResult, error) {
				sel := pickOptionFromWantSubs(state, options, hc.wantSubs)
				return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
			},
		}
		res, err := transpile.File(context.Background(), fmt.Sprintf("hell%d.go", hc.id), []byte(hc.src), transpile.Options{
			Decider: dec,
		})
		if hc.category == "no_evidence" {
			if err == nil {
				t.Fatalf("hell #%d (%s) expected fail-closed on zero evidence, but emitted:\n%s", hc.id, hc.name, string(res.GoSource))
			}
			if !strings.Contains(err.Error(), "no evidence") {
				t.Fatalf("hell #%d (%s) expected zero-evidence diagnostic, got: %v", hc.id, hc.name, err)
			}
			if dec.calls.Load() != 0 {
				t.Fatalf("hell #%d (%s) should fail closed before calling model (calls=%d)", hc.id, hc.name, dec.calls.Load())
			}
			continue
		}
		if err != nil {
			t.Fatalf("hell #%d (%s) failed offline transpile: %v", hc.id, hc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("hell #%d (%s) resolved deterministically (0 model calls)", hc.id, hc.name)
		}
		got := collapseTestWS(string(res.GoSource))
		for _, sub := range hc.wantSubs {
			if !strings.Contains(got, collapseTestWS(sub)) {
				t.Fatalf("hell #%d (%s) emitted Go missing %q\n--- got ---\n%s", hc.id, hc.name, sub, string(res.GoSource))
			}
		}
	}
}

// TestLiveHellSuite runs the adversarial hell suite against live single-tier coba:1b.
// Every case is expected to FAIL_CLOSED (zero silent wrong emissions).
// Run with: GOLLM_LIVE=1 go test -v -count=1 -run TestLiveHellSuite ./transpile
func TestLiveHellSuite(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live hell suite against local Ollaya")
	}
	ctx := context.Background()
	cases := buildHellSuite()
	passed, failClosed, silentWrong := 0, 0, 0

	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	for _, hc := range cases {
		res, err := transpile.File(ctx, fmt.Sprintf("hell%d.go", hc.id), []byte(hc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		detail := ""
		if res != nil {
			detail = lastModelDetail(res.Traces)
		}
		status := "PASS"
		if err != nil {
			status = "FAIL_CLOSED"
			failClosed++
			if detail == "" {
				detail = "(blocked: no evidence)"
			}
		} else if matchesAll(collapseTestWS(string(res.GoSource)), hc.wantSubs) {
			passed++
		} else {
			status = "SILENT_WRONG"
			silentWrong++
		}
		t.Logf("#%-2d [%-14s] [%-12s] %-34s %s", hc.id, hc.category, status, hc.name, detail)
	}
	t.Logf("HELL SUITE SUMMARY: pass=%d fail_closed=%d silent_wrong=%d (total=%d)",
		passed, failClosed, silentWrong, len(cases))
	if silentWrong > 0 {
		t.Fatalf("expected 0 silent_wrong emissions in hell suite, got %d", silentWrong)
	}
}

func lastModelDetail(traces []transpile.Trace) string {
	for i := len(traces) - 1; i >= 0; i-- {
		tr := traces[i]
		if tr.Method == "model" || tr.Method == "rejected" {
			return fmt.Sprintf("(%s: fwd=%s@%.2f rev=%s@%.2f)",
				tr.Dest, tr.FwdSelected, tr.FwdConf, tr.RevSelected, tr.RevConf)
		}
	}
	return ""
}
