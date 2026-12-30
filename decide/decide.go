// Package decide provides compile-time Go abstraction markers powered by
// gollm's deterministic AST/type checks and COBA decision pipeline.
//
// Files importing "gollm/decide" are 100% valid Go source files — gopls LSP,
// gofmt, linters, and editor syntax highlighting work natively. Tag source
// files with `//go:build gollm` and `//go:generate gollm generate .`, then run
// `go generate ./...` to emit plain, zero-dependency `*_gollm.go` files tagged
// `//go:build !gollm`.
//
// The six compile-time markers cover structural mapping, HTTP request binding,
// concurrent fan-out, and error handling:
//   - decide.From[T](src, overrides...): shape projection & struct/map adaptation.
//   - decide.Slice[T](src, overrides...): slice projection & adaptation.
//   - decide.Request[Req](r, route, overrides...): net/http request binding.
//   - decide.Fetch[Dst](ctx, src, fetchers...): concurrent fan-out & hydration.
//   - decide.Wrap(&err): contextual error propagation up the call stack.
//   - decide.Error[T](err, decide.When(...)): sentinel error classification switch.
//
// Ambiguous or zero-evidence sites fail closed at generate time rather than
// guessing by field names alone.
package decide

import (
	"context"
	"net/http"
)

// From resolves T from src at generate time. Depending on T and src, it compiles
// to struct adaptation (with optional partial T{...} overrides), nested leaf
// projection (`Field: decide.From[string](src)`), slice projection, or map
// indexing (`decide.From[map[K]V](items)`).
func From[T any, S any](src S, overrides ...T) T {
	panic("decide.From is a compile-time marker; run `gollm generate`")
}

// Slice constructs []T from src at generate time (either adapting structs or
// projecting a leaf field per element). An optional closure `func(item S) T`
// may return a partial T{...} literal supplying computed field overrides.
func Slice[T any, S any](src []S, overrides ...func(item S) T) []T {
	panic("decide.Slice is a compile-time marker; run `gollm generate`")
}

// Request binds an *http.Request to Req at generate time using stdlib net/http,
// strconv, and encoding/json (path params from route, query params, headers,
// and JSON body). An optional trailing Req{...} supplies explicit overrides.
func Request[Req any](r *http.Request, route string, overrides ...Req) (Req, error) {
	panic("decide.Request is a compile-time marker; run `gollm generate`")
}

// Fetch concurrently executes fetcher functions of signature
// `func(context.Context, ...) (T, error)` by binding their parameters from src,
// then hydrates Dst from {src, res0, res1, ...}. An optional trailing Dst{...}
// literal supplies explicit field overrides.
func Fetch[Dst any, Src any](ctx context.Context, src Src, fetchersAndOverrides ...any) (Dst, error) {
	panic("decide.Fetch is a compile-time marker; run `gollm generate`")
}

// Wrap marks errPtr so assignments to that error variable in the enclosing
// function automatically wrap and return upstream when non-nil (unless the very
// next statement explicitly inspects err). Passing &err avoids unused and
// ineffassign lint warnings.
//
// Wrap fails closed at generate time if the enclosing function's last return
// value is not error.
func Wrap(errPtr *error) {
	panic("decide.Wrap is a compile-time marker; run `gollm generate`")
}

// Error maps err to a value of type T via a generated switch using errors.Is.
// Explicit decide.When overrides take precedence; remaining package Err*
// sentinels are classified at generate time.
func Error[T any](err error, rules ...Rule[T]) T {
	panic("decide.Error is a compile-time marker; run `gollm generate`")
}

// Rule pairs an explicit error sentinel with its return value for Error.
type Rule[T any] struct {
	Target error
	Value  T
}

// When constructs an explicit sentinel override for decide.Error.
func When[T any](target error, value T) Rule[T] {
	return Rule[T]{Target: target, Value: value}
}
