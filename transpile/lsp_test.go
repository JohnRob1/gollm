package transpile_test

import (
	"context"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

func TestEvidenceSchemaPopulatesTagWrittenUsedDoc(t *testing.T) {
	src := []byte(`package billing

import "gollm/decide"

type BillingRecord struct {
	UserEmail   string ` + "`db:\"street_addr\"`" + ` // mailing street address
	ContactAddr string ` + "`json:\"email\" validate:\"email\"`" + ` // verified SMTP recipient
}

type InvoiceSummary struct {
	Email string
}

func populate(b *BillingRecord, street, addr string) {
	b.UserEmail = street
	b.ContactAddr = addr
	formatPostalLabel(b.UserEmail)
	sendSMTP(b.ContactAddr)
}

func formatPostalLabel(s string) {}
func sendSMTP(s string)          {}

func ToInvoiceSummary(b BillingRecord) InvoiceSummary {
	return decide.From[InvoiceSummary](b)
}`)

	var gotOpts []decision.Option
	dec := &mockDecider{
		fn: func(_ string, _ string, opts []decision.Option) (decision.ChoiceResult, error) {
			if gotOpts == nil {
				gotOpts = append([]decision.Option(nil), opts...)
			}
			return decision.ChoiceResult{Selected: "ContactAddr", Confidence: 0.95}, nil
		},
	}

	if _, err := transpile.File(context.Background(), "billing.go", src, transpile.Options{Decider: dec}); err != nil {
		t.Fatalf("transpile failed: %v", err)
	}
	if len(gotOpts) != 2 {
		t.Fatalf("expected 2 options, got %d", len(gotOpts))
	}

	byLabel := make(map[string]string, len(gotOpts))
	for _, o := range gotOpts {
		byLabel[o.Label] = o.Description
	}
	contact := byLabel["ContactAddr"]
	for _, want := range []string{`tag: json="email" validate="email"`, "written: addr", "used: sendSMTP", "doc: verified SMTP recipient"} {
		if !strings.Contains(contact, want) {
			t.Fatalf("ContactAddr description %q missing %q", contact, want)
		}
	}
	user := byLabel["UserEmail"]
	for _, want := range []string{`tag: db="street_addr"`, "written: street", "used: formatPostalLabel", "doc: mailing street address"} {
		if !strings.Contains(user, want) {
			t.Fatalf("UserEmail description %q missing %q", user, want)
		}
	}
}
