package transpile_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"gollm/decision"
	"gollm/decision/noul"
	"gollm/transpile"
)

type handleRealCase struct {
	name             string
	repo             string
	source           string
	evidenceLevel    string // "msg_only", "doc_only", "doc_and_msg", "mixed", "zero_evidence"
	expectFailClosed bool
	src              string
	wantSubs         []string
}

func buildHandleRealWorldCases() []handleRealCase {
	return []handleRealCase{
		{
			name:   "GiteaBaseErrorsToHTTPStatus",
			repo:   "go-gitea/gitea",
			source: "modules/util/error.go:17",
			src: `package util

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrInvalidArgument  = errors.New("invalid argument")
	ErrPermissionDenied = errors.New("permission denied")
	ErrNotExist         = errors.New("resource does not exist")
	ErrAlreadyExist     = errors.New("resource already exists") // 409 Conflict
	ErrTooMany          = errors.New("rate limit exceeded")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotExist, http.StatusNotFound),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrNotExist):",
				"return http.StatusNotFound",
				"case errors.Is(err, ErrInvalidArgument):",
				"return http.StatusBadRequest",
				"case errors.Is(err, ErrPermissionDenied):",
				"return http.StatusForbidden",
				"case errors.Is(err, ErrAlreadyExist):",
				"return http.StatusConflict",
				"case errors.Is(err, ErrTooMany):",
				"return http.StatusTooManyRequests",
			},
		},
		{
			name:   "ZitadelKindsToHTTPStatus",
			repo:   "zitadel/zitadel",
			source: "internal/api/http/error.go:35",
			src: `package zhttp

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrUnauthenticated    = errors.New("missing or invalid authentication credentials")
	ErrPermissionDenied   = errors.New("caller does not have permission for this resource")
	ErrResourceExhausted  = errors.New("too many requests; quota exceeded")
	ErrInternal           = errors.New("unexpected internal server failure")
	ErrConflict           = errors.New("resource already exists")
)

func StatusCode(err error) int {
	return decide.Error[int](err,
		decide.When(ErrConflict, http.StatusConflict),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrConflict):",
				"return http.StatusConflict",
				"case errors.Is(err, ErrUnauthenticated):",
				"return http.StatusUnauthorized",
				"case errors.Is(err, ErrPermissionDenied):",
				"return http.StatusForbidden",
				"case errors.Is(err, ErrResourceExhausted):",
				"return http.StatusTooManyRequests",
				"case errors.Is(err, ErrInternal):",
				"return http.StatusInternalServerError",
			},
		},
		{
			name:   "EtcdSentinelErrorsToHTTPStatus",
			repo:   "etcd-io/etcd",
			source: "api/v3rpc/rpctypes/error.go:24",
			src: `package rpctypes

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrEmptyKey      = errors.New("etcdserver: key is not provided")
	ErrKeyNotFound   = errors.New("etcdserver: key not found")
	ErrDuplicateKey  = errors.New("etcdserver: duplicate key given in txn request")
	ErrInvalidSort   = errors.New("etcdserver: invalid sort option")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrEmptyKey, http.StatusBadRequest),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrEmptyKey):",
				"return http.StatusBadRequest",
				"case errors.Is(err, ErrKeyNotFound):",
				"return http.StatusNotFound",
				"case errors.Is(err, ErrDuplicateKey):",
				"return http.StatusConflict",
				"case errors.Is(err, ErrInvalidSort):",
				"return http.StatusBadRequest",
			},
		},
		{
			name:          "VaultLogicalErrorsDocAndMsg",
			repo:          "hashicorp/vault",
			source:        "sdk/logical/error.go:20",
			evidenceLevel: "doc_and_msg",
			src: `package logical

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrUnsupportedPath is returned if the path is not supported by the logical backend.
	ErrUnsupportedPath = errors.New("unsupported path")

	// ErrInvalidRequest is returned if the request is invalid
	ErrInvalidRequest = errors.New("invalid request")

	// ErrPermissionDenied is returned if the client is not authorized
	ErrPermissionDenied = errors.New("permission denied")

	// ErrInvalidToken is returned if the token is revoked, expired, or non-existent
	ErrInvalidToken = errors.New("invalid token")

	// ErrUpstreamRateLimited is returned when Vault receives a rate limited response from an upstream
	ErrUpstreamRateLimited = errors.New("upstream rate limited")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrUnsupportedPath, http.StatusNotFound),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrUnsupportedPath):",
				"return http.StatusNotFound",
				"case errors.Is(err, ErrInvalidRequest):",
				"return http.StatusBadRequest",
				"case errors.Is(err, ErrPermissionDenied):",
				"return http.StatusForbidden",
				"case errors.Is(err, ErrInvalidToken):",
				"return http.StatusUnauthorized",
				"case errors.Is(err, ErrUpstreamRateLimited):",
				"return http.StatusTooManyRequests",
			},
		},
		{
			name:          "MobyErrdefsDocOnly",
			repo:          "moby/moby",
			source:        "errdefs/defs.go:3",
			evidenceLevel: "doc_only",
			src: `package errdefs

import (
	"net/http"
	"gollm/decide"
)

type sentinel int

func (sentinel) Error() string { return "" }

var (
	// ErrNotFound signals that the requested object doesn't exist
	ErrNotFound = sentinel(1)
	// ErrConflict signals that some internal state conflicts with the requested action and can't be performed.
	ErrConflict = sentinel(2)
	// ErrUnauthorized is used to signify that the user is not authorized to perform a specific action
	ErrUnauthorized = sentinel(3)
	// ErrForbidden signals that the requested action cannot be performed under any circumstances.
	ErrForbidden = sentinel(4)
	// ErrSystem signals that some internal error occurred.
	ErrSystem = sentinel(5)
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotFound, http.StatusNotFound),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrNotFound):",
				"return http.StatusNotFound",
				"case errors.Is(err, ErrConflict):",
				"return http.StatusConflict",
				"case errors.Is(err, ErrUnauthorized):",
				"return http.StatusUnauthorized",
				"case errors.Is(err, ErrForbidden):",
				"return http.StatusForbidden",
				"case errors.Is(err, ErrSystem):",
				"return http.StatusInternalServerError",
			},
		},
		{
			name:          "PrometheusStorageMixedEvidence",
			repo:          "prometheus/prometheus",
			source:        "storage/interface.go:31",
			evidenceLevel: "mixed",
			src: `package storage

import (
	"errors"
	"net/http"
	"gollm/decide"
)

type dupErr struct{}

func (dupErr) Error() string { return "" }

var (
	ErrNotFound = errors.New("not found")
	// ErrOutOfOrderSample is when out of order support is disabled and the sample is out of order.
	ErrOutOfOrderSample = errors.New("out of order sample")
	// ErrOutOfBounds is when out of order support is disabled and the sample is older than the min valid time for the append.
	ErrOutOfBounds = errors.New("out of bounds")
	// ErrDuplicateSampleForTimestamp is when the sample has same timestamp but different value.
	ErrDuplicateSampleForTimestamp = dupErr{}
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotFound, http.StatusNotFound),
	)
}`,
			wantSubs: []string{
				"case errors.Is(err, ErrNotFound):",
				"return http.StatusNotFound",
				"case errors.Is(err, ErrOutOfOrderSample):",
				"return http.StatusBadRequest",
				"case errors.Is(err, ErrOutOfBounds):",
				"return http.StatusBadRequest",
				"case errors.Is(err, ErrDuplicateSampleForTimestamp):",
				"return http.StatusConflict",
			},
		},
		{
			name:             "ZeroEvidenceSentinelFailClosed",
			repo:             "gollm/hell",
			source:           "handle_realworld_test.go",
			evidenceLevel:    "zero_evidence",
			expectFailClosed: true,
			src: `package hell

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	ErrKnown  = errors.New("not found")
	ErrOpaque = errors.New("")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrKnown, http.StatusNotFound),
	)
}`,
		},
	}
}

func TestHandleManyRealWorldOffline(t *testing.T) {
	wantBySentinel := map[string]string{
		"ErrInvalidArgument":             "http.StatusBadRequest",
		"ErrPermissionDenied":            "http.StatusForbidden",
		"ErrAlreadyExist":                "http.StatusConflict",
		"ErrTooMany":                     "http.StatusTooManyRequests",
		"ErrUnauthenticated":             "http.StatusUnauthorized",
		"ErrResourceExhausted":           "http.StatusTooManyRequests",
		"ErrInternal":                    "http.StatusInternalServerError",
		"ErrKeyNotFound":                 "http.StatusNotFound",
		"ErrDuplicateKey":                "http.StatusConflict",
		"ErrInvalidSort":                 "http.StatusBadRequest",
		"ErrInvalidRequest":              "http.StatusBadRequest",
		"ErrInvalidToken":                "http.StatusUnauthorized",
		"ErrUpstreamRateLimited":         "http.StatusTooManyRequests",
		"ErrConflict":                    "http.StatusConflict",
		"ErrUnauthorized":                "http.StatusUnauthorized",
		"ErrForbidden":                   "http.StatusForbidden",
		"ErrSystem":                      "http.StatusInternalServerError",
		"ErrOutOfOrderSample":            "http.StatusBadRequest",
		"ErrOutOfBounds":                 "http.StatusBadRequest",
		"ErrDuplicateSampleForTimestamp": "http.StatusConflict",
	}

	for _, tc := range buildHandleRealWorldCases() {
		dec := &mockDecider{
			fn: func(state, _ string, _ []decision.Option) (decision.ChoiceResult, error) {
				for name, status := range wantBySentinel {
					if strings.Contains(state, "Error sentinel "+name+" ") {
						return decision.ChoiceResult{Selected: status, Confidence: 0.95}, nil
					}
				}
				t.Fatalf("unexpected sentinel prompt: %s", state)
				return decision.ChoiceResult{}, nil
			},
		}
		res, err := transpile.File(context.Background(), tc.name+".go", []byte(tc.src), transpile.Options{Decider: dec})
		if tc.expectFailClosed {
			if err == nil || !strings.Contains(err.Error(), "no evidence") {
				t.Fatalf("%s expected zero-evidence fail-closed, got: %v", tc.name, err)
			}
			if dec.calls.Load() != 0 {
				t.Fatalf("%s should fail closed before calling model (calls=%d)", tc.name, dec.calls.Load())
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s failed offline transpile: %v", tc.name, err)
		}
		if dec.calls.Load() == 0 {
			t.Fatalf("%s made 0 model calls; expected non-deterministic sentinel classification", tc.name)
		}
		got := string(res.GoSource)
		for _, sub := range tc.wantSubs {
			if !strings.Contains(got, sub) {
				t.Fatalf("%s missing %q in emitted Go:\n%s", tc.name, sub, got)
			}
		}
	}
}

func TestLiveHandleManyRealWorld(t *testing.T) {
	if os.Getenv("GOLLM_LIVE") != "1" {
		t.Skip("set GOLLM_LIVE=1 to run live decide.Error real-world benchmark")
	}
	ctx := context.Background()
	t.Setenv("GOLLM_HTTP_MODEL", "coba:1b")
	_, _ = noul.Noul(ctx, "warmup", "warmup")

	passed, failClosed, wrong := 0, 0, 0
	for _, tc := range buildHandleRealWorldCases() {
		res, err := transpile.File(ctx, tc.name+".go", []byte(tc.src), transpile.Options{
			Model:         "coba:1b",
			MinConfidence: 0.70,
			MinMargin:     0.40,
		})
		if err != nil {
			failClosed++
			t.Logf("[FAIL_CLOSED] [%-13s] %s (%s)", tc.evidenceLevel, tc.name, tc.repo)
			continue
		}
		got := string(res.GoSource)
		if !tc.expectFailClosed && matchesAll(got, tc.wantSubs) {
			passed++
			t.Logf("[PASS       ] [%-13s] %s (%s)", tc.evidenceLevel, tc.name, tc.repo)
		} else {
			wrong++
			t.Logf("[WRONG      ] [%-13s] %s (%s)\n%s", tc.evidenceLevel, tc.name, tc.repo, got)
		}
	}
	t.Logf("LIVE HANDLE.MANY SUMMARY: pass=%d fail_closed=%d wrong=%d (total=%d)", passed, failClosed, wrong, passed+failClosed+wrong)
	if wrong > 0 {
		t.Fatalf("expected 0 wrong emissions, got %d", wrong)
	}
}
