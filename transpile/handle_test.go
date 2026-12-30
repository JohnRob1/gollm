package transpile_test

import (
	"context"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/transpile"
)

func TestHandleUpstreamWrapsAndExcludesSecrets(t *testing.T) {
	src := []byte(`//go:build gollm

package orders

import (
	"context"
	"gollm/decide"
)

type Order struct{ ID string }
type Receipt struct{ OrderID string }
type DB interface {
	GetOrder(ctx context.Context, tenantID, orderID string) (Order, error)
}
type Stripe interface {
	Charge(ctx context.Context, cardToken string, amountCents int64) error
}

func ChargeOrder(ctx context.Context, tenantID, orderID, cardToken string, amountCents int64, db DB, stripe Stripe) (rec Receipt, err error) {
	decide.Wrap(&err)

	ord, err := db.GetOrder(ctx, tenantID, orderID)
	err = stripe.Charge(ctx, cardToken, amountCents)

	return Receipt{OrderID: ord.ID}, nil
}`)

	res, err := transpile.File(context.Background(), "orders.go", src, transpile.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	for _, want := range []string{
		`//go:build !gollm`,
		`"fmt"`,
		`fmt.Errorf("get order (tenantID=%s orderID=%s): %w", tenantID, orderID, err)`,
		`fmt.Errorf("charge (amountCents=%d): %w", amountCents, err)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{
		`gollm/decide`,
		`decide.Wrap`,
		`cardToken, err`,
		`cardToken=%s`,
	} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("unexpected %q in emitted Go:\n%s", unwanted, got)
		}
	}
}

func TestHandleUpstreamRespectsExplicitIf(t *testing.T) {
	src := []byte(`package cfg

import (
	"errors"
	"os"
	"gollm/decide"
)

func ReadOptional(path string) (data []byte, err error) {
	decide.Wrap(&err)

	data, err = os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}`)

	res, err := transpile.File(context.Background(), "cfg.go", src, transpile.Options{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	if strings.Contains(got, "fmt.Errorf") {
		t.Fatalf("expected explicit if errors.Is to skip auto-wrap, got:\n%s", got)
	}
	if !strings.Contains(got, "errors.Is(err, os.ErrNotExist)") {
		t.Fatalf("explicit if errors.Is should be preserved:\n%s", got)
	}
}

func TestHandleUpstreamFailsClosedWithoutErrorReturn(t *testing.T) {
	src := []byte(`package main

import (
	"os"
	"gollm/decide"
)

func run() {
	var err error
	decide.Wrap(&err)
	err = os.Remove("tmp")
}`)

	_, err := transpile.File(context.Background(), "main.go", src, transpile.Options{})
	if err == nil || !strings.Contains(err.Error(), "last return value to be error") {
		t.Fatalf("expected fail-closed error when function does not return error, got: %v", err)
	}
}

func TestHandleManyWithWhenOverrides(t *testing.T) {
	src := []byte(`package api

import (
	"errors"
	"net/http"
	"os"
	"gollm/decide"
)

var ErrNotFound = errors.New("not found")

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(os.ErrNotExist, http.StatusNotFound),
	)
}

func ToPublicErr(err error) error {
	return decide.Error[error](err,
		decide.When(os.ErrNotExist, ErrNotFound),
	)
}`)

	dec := &mockDecider{
		fn: func(_ string, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
			return decision.ChoiceResult{Selected: "http.StatusNotFound", Confidence: 0.95}, nil
		},
	}
	res, err := transpile.File(context.Background(), "api.go", src, transpile.Options{Decider: dec})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := string(res.GoSource)
	for _, want := range []string{
		`case errors.Is(err, os.ErrNotExist):`,
		`case errors.Is(err, ErrNotFound):`,
		`return http.StatusNotFound`,
		`return http.StatusInternalServerError`,
		`return ErrNotFound`,
		`return nil`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in emitted Go:\n%s", want, got)
		}
	}
	if strings.Contains(got, "gollm/decide") || strings.Contains(got, "decide.Error") || strings.Contains(got, "decide.When") {
		t.Fatalf("expected handle markers to be stripped:\n%s", got)
	}
}
