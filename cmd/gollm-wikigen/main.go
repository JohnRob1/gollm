//go:generate go run .

// Command gollm-wikigen generates wiki/decision/<abstraction>.md by running
// canonical valid-Go examples directly through gollm/transpile with a recording
// Decider. Because prompts are captured live from the compiler, the wiki
// updates automatically whenever prompt formatting changes in transpile/*.go.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gollm/decision"
	"gollm/transpile"
)

type capturedPrompt struct {
	State        string
	Instructions string
	Options      []decision.Option
	Selected     string
}

type recordingDecider struct {
	seen    map[string]bool
	prompts []capturedPrompt
	choose  func(state, instr string, opts []decision.Option) string
}

func newRecordingDecider(choose func(state, instr string, opts []decision.Option) string) *recordingDecider {
	return &recordingDecider{
		seen:   make(map[string]bool),
		choose: choose,
	}
}

func (r *recordingDecider) Choice(_ context.Context, state, instr string, opts ...decision.Option) (decision.ChoiceResult, error) {
	sel := r.choose(state, instr, opts)
	key := state + "\x00" + instr
	if !r.seen[key] {
		r.seen[key] = true
		cp := make([]decision.Option, len(opts))
		copy(cp, opts)
		r.prompts = append(r.prompts, capturedPrompt{
			State:        state,
			Instructions: instr,
			Options:      cp,
			Selected:     sel,
		})
	}
	return decision.ChoiceResult{Selected: sel, Confidence: 0.95}, nil
}

type wikiSpec struct {
	Slug           string
	Title          string
	API            string
	Summary        string
	PromptFiles    []string
	PromptTemplate string
	Filename       string
	Src            string
	Choose         func(state, instr string, opts []decision.Option) string
}

func wikiSpecs() []wikiSpec {
	return []wikiSpec{
		{
			Slug:        "from",
			Title:       "Shape Projection & Adaptation (`decide.From`)",
			API:         "`decide.From[T](src, overrides...)`",
			Summary:     "Adapts structs (including renamed fields and nested flattening), projects leaf fields, or indexes slices into `map[K]V`. Deterministic exact-name and unique-type matches never call the model; `COBA` only resolves ambiguous candidates backed by tags, refs, or doc comments.",
			PromptFiles: []string{"transpile/resolve.go", "transpile/lsp.go"},
			PromptTemplate: `State (struct):  Converting <srcStruct> to <dstStruct>. Target field: <targetPhrase>. [<targetDoc>]
State (map key): Indexing <srcStruct> slice into map <destLabel> (<keyHint>). Choose the field used as the map key.
Instructions:    Which source field maps to <targetPhrase>?
Option desc:     tag: <tag|none> | written: <refs|unknown> | used: <refs|unknown> | doc: <doc|none>`,
			Filename:    "from.go",
			Src: `//go:build gollm

package billing

import "gollm/decide"

type EmailAddress struct {
	Email       string // primary email address
	IsActivated bool   // whether the email address has been verified
	IsPrimary   bool   // whether this is the user's primary email
}

type APIEmail struct {
	Email    string
	Verified bool
	Primary  bool
}

func ToAPIEmail(e EmailAddress) APIEmail {
	return decide.From[APIEmail](e)
}

func IndexByEmail(emails []EmailAddress) map[string]APIEmail {
	return decide.From[map[string]APIEmail](emails)
}
`,
			Choose: func(state, _ string, opts []decision.Option) string {
				if strings.Contains(state, "verified") {
					return "IsActivated"
				}
				if strings.Contains(state, "primary") {
					return "IsPrimary"
				}
				if strings.Contains(state, "index by email") {
					return "Email"
				}
				return opts[0].Label
			},
		},
		{
			Slug:        "slice",
			Title:       "Slice Projection & Adaptation (`decide.Slice`)",
			API:         "`decide.Slice[T](items, func(item S) T)`",
			Summary:     "Builds a nil-guarded `make([]T, len(items))` loop adapting structs (with optional inline `func(item S) T` overrides) or projecting a single field from every element.",
			PromptFiles: []string{"transpile/transpile.go", "transpile/resolve.go"},
			PromptTemplate: `State:        Converting <srcStruct> to <dstStruct>. Target field: <targetPhrase>. [<targetDoc>]
Instructions: Which source field maps to <targetPhrase>?
Option desc:  tag: <tag|none> | written: <refs|unknown> | used: <refs|unknown> | doc: <doc|none>`,
			Filename:    "slice.go",
			Src: `//go:build gollm

package users

import "gollm/decide"

type Account struct {
	Login string // unique account username handle
	Bio   string // optional user biography
}

func ExtractUsernames(accounts []Account) []string {
	return decide.Slice[string](accounts)
}
`,
			Choose: func(_, _ string, _ []decision.Option) string {
				return "Login"
			},
		},
		{
			Slug:        "request",
			Title:       "HTTP Request Binding (`decide.Request`)",
			API:         "`decide.Request[Req](r, route, overrides...)`",
			Summary:     "Binds a stdlib `*http.Request` into a typed struct using `r.PathValue`, `r.URL.Query().Get`, `r.Header.Get`, `strconv`, and `json.NewDecoder(r.Body)`. Explicit `path`/`query`/`header`/`json` tags are deterministic; fields backed only by doc comments or ambiguous tags are classified by `COBA`.",
			PromptFiles: []string{"transpile/request_support.go", "transpile/lsp.go"},
			PromptTemplate: `State:        Binding HTTP request "<route>" into <dstStruct>.<fieldName> (<fieldType>). Evidence: tag: <tag|none> | doc: <doc|none>.
Instructions: Which HTTP request source provides <humanizedFieldName> (<fieldType>)?
Option desc:  <sourceKindDesc> (<generatedGoExpr>)`,
			Filename:    "request.go",
			Src: `//go:build gollm

package api

import (
	"net/http"
	"gollm/decide"
)

type SearchReq struct {
	OrgID     string // URL path parameter identifying the organization
	QueryText string // URL query string parameter for the search term
	TraceID   string // HTTP request header carrying the trace ID
}

func ParseSearch(r *http.Request) (SearchReq, error) {
	return decide.Request[SearchReq](r, "GET /orgs/{org_id}/search")
}
`,
			Choose: func(state, _ string, _ []decision.Option) string {
				switch {
				case strings.Contains(state, ".OrgID ("):
					return "path:org_id"
				case strings.Contains(state, ".QueryText ("):
					return "query"
				default:
					return "header"
				}
			},
		},
		{
			Slug:        "fetch",
			Title:       "Concurrent Fan-Out & Hydration (`decide.Fetch`)",
			API:         "`decide.Fetch[Dst](ctx, src, fetchers..., Dst{...})`",
			Summary:     "Binds fetcher parameters from `src` (Stage A), executes fetchers concurrently with stdlib `sync.WaitGroup` + `sync.Once` + `context.WithCancel`, nil-checks dereferenced `*T` results, and hydrates `Dst` from `{src, res0, res1, ...}` (Stage B).",
			PromptFiles: []string{"transpile/gather_support.go", "transpile/resolve.go"},
			PromptTemplate: `State:        Hydrating <dstStruct>.<fieldName> (<fieldType>) from concurrent fetchers. [<targetDoc>]
Instructions: Which fetched result field provides <dstStruct>.<fieldName>?
Option desc:  source: <fetcherExpr> | tag: <tag|none> | written: <refs|unknown> | used: <refs|unknown> | doc: <doc|none>`,
			Filename:    "fetch.go",
			Src: `//go:build gollm

package orders

import (
	"context"
	"gollm/decide"
)

type OrderReq struct {
	OrderID    string // unique order identifier
	CustomerID string // unique customer identifier
}

type UserProfile struct {
	DisplayName string // customer full display name
}

type OrderDetails struct {
	OrderID      string
	CustomerName string // customer display name shown on receipts
}

// fetchProfile loads a user profile by customer identifier.
func fetchProfile(ctx context.Context, userID string) (UserProfile, error) {
	return UserProfile{}, nil
}

func LoadOrderDetails(ctx context.Context, req OrderReq) (OrderDetails, error) {
	return decide.Fetch[OrderDetails](ctx, req, fetchProfile)
}
`,
			Choose: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(state, "user id") || strings.Contains(state, "userID") {
					return "req.CustomerID"
				}
				return "fetchProfile.DisplayName"
			},
		},
		{
			Slug:        "error",
			Title:       "Sentinel Error Classification (`decide.Error` + `decide.When`)",
			API:         "`decide.Error[T](err, decide.When(...))`",
			Summary:     "Lowers error-to-value mapping into a typed `switch { case errors.Is(...): ... }`. Explicit `decide.When` overrides run deterministically first; unmentioned package `Err*` sentinels with doc comments or `errors.New` messages are classified by `COBA` across the closed `http.Status*` set.",
			PromptFiles: []string{"transpile/handle_support.go"},
			PromptTemplate: `State:        Error sentinel <sentinelName> (message: "<errMsg>"|none | doc: <doc|none>). Choose the matching HTTP status code.
Instructions: Which HTTP status code best matches this error sentinel?
Option desc:  <httpStatusConstantAndMeaning>`,
			Filename:    "errors.go",
			Src: `//go:build gollm

package api

import (
	"errors"
	"net/http"
	"gollm/decide"
)

var (
	// ErrInvalidArgument indicates malformed or invalid client input.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrPermissionDenied indicates the caller lacks access rights.
	ErrPermissionDenied = errors.New("permission denied")
	// ErrNotExist indicates the requested resource was not found.
	ErrNotExist = errors.New("resource does not exist")
)

func HTTPStatus(err error) int {
	return decide.Error[int](err,
		decide.When(ErrNotExist, http.StatusNotFound),
	)
}
`,
			Choose: func(state, _ string, _ []decision.Option) string {
				if strings.Contains(state, "ErrInvalidArgument") {
					return "http.StatusBadRequest"
				}
				return "http.StatusForbidden"
			},
		},
		{
			Slug:        "wrap",
			Title:       "Contextual Error Propagation (`decide.Wrap`)",
			API:         "`decide.Wrap(&err)`",
			Summary:     "100% deterministic AST/`go/types` rewrite (0 model calls). Inserts `if err != nil { return <zero>, fmt.Errorf(\"<action> (<safe vars>): %w\", ..., err) }` after assignments to `err`, excludes sensitive/PII var names, and leaves explicit `if`/`switch` checks untouched.",
			PromptFiles:    []string{"transpile/handle_support.go"},
			PromptTemplate: `None — 100% deterministic AST/go/types rewrite (0 model calls).`,
			Filename:       "wrap.go",
			Src: `//go:build gollm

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
}
`,
			Choose: func(_, _ string, _ []decision.Option) string { return "" },
		},
	}
}

func renderAllWikiFiles() (map[string][]byte, error) {
	files := make(map[string][]byte)
	specs := wikiSpecs()

	var idx bytes.Buffer
	idx.WriteString("<!-- Code generated by gollm-wikigen; DO NOT EDIT. Run: go generate ./cmd/gollm-wikigen -->\n\n")
	idx.WriteString("# `gollm/decide` Decision Prompt Wiki\n\n")
	idx.WriteString("Every page in this directory is **generated directly from the live `transpile` package** using `recordingDecider`, so prompt text (`State`, `Instructions`, and `Options`) and emitted Go automatically stay in sync with the code.\n\n")
	idx.WriteString("Regenerate with:\n\n```sh\ngo generate ./cmd/gollm-wikigen\n```\n\n")
	idx.WriteString("| Abstraction | API | Model Calls in Example | Prompt Source |\n")
	idx.WriteString("|---|---|---:|---|\n")

	for _, sp := range specs {
		rec := newRecordingDecider(sp.Choose)
		res, err := transpile.File(context.Background(), sp.Filename, []byte(sp.Src), transpile.Options{
			Decider:       rec,
			MinConfidence: 0.70,
			MinMargin:     0.40,
			Model:         "coba:1b",
		})
		if err != nil {
			return nil, fmt.Errorf("transpile wiki example %s: %w", sp.Slug, err)
		}

		var links []string
		for _, pf := range sp.PromptFiles {
			links = append(links, fmt.Sprintf("[`%s`](../../%s)", pf, pf))
		}
		fmt.Fprintf(&idx, "| [%s](%s.md) | %s | %d | %s |\n",
			sp.Title, sp.Slug, sp.API, len(rec.prompts), strings.Join(links, ", "))

		var page bytes.Buffer
		page.WriteString("<!-- Code generated by gollm-wikigen; DO NOT EDIT. Run: go generate ./cmd/gollm-wikigen -->\n\n")
		fmt.Fprintf(&page, "# %s\n\n", sp.Title)
		fmt.Fprintf(&page, "**API:** %s\n\n", sp.API)
		fmt.Fprintf(&page, "**Prompt source:** %s\n\n", strings.Join(links, ", "))
		fmt.Fprintf(&page, "%s\n\n", sp.Summary)
		page.WriteString("## Before (`//go:build gollm`)\n\n```go\n")
		page.WriteString(strings.TrimSpace(sp.Src))
		page.WriteString("\n```\n\n")
		page.WriteString("## After (`//go:build !gollm`, emitted by `transpile.File`)\n\n```go\n")
		page.WriteString(strings.TrimSpace(string(res.GoSource)))
		page.WriteString("\n```\n\n")
		page.WriteString("## Prompt Template & Replaced Slots\n\n```text\n")
		page.WriteString(strings.TrimSpace(sp.PromptTemplate))
		page.WriteString("\n```\n\n")
		page.WriteString("## Live Prompt(s) Sent to `coba:1b`\n\n")
		if len(rec.prompts) == 0 {
			page.WriteString("_0 model calls — this abstraction is 100% deterministic AST/`go/types` lowering._\n")
		} else {
			page.WriteString("> Every decision below runs **twice** (forward + reversed option order) and must clear `min_confidence = 0.70`, `min_margin = 0.40`, and the zero-evidence gate.\n\n")
			for i, p := range rec.prompts {
				fmt.Fprintf(&page, "### Decision %d (chosen in example: `%s`)\n\n", i+1, p.Selected)
				fmt.Fprintf(&page, "**State:**\n\n```text\n%s\n```\n\n", p.State)
				fmt.Fprintf(&page, "**Instructions:**\n\n```text\n%s\n```\n\n", p.Instructions)
				page.WriteString("**Options (forward order):**\n\n| Label | Description |\n|---|---|\n")
				for _, o := range p.Options {
					desc := strings.ReplaceAll(o.Description, "|", `\|`)
					fmt.Fprintf(&page, "| `%s` | %s |\n", o.Label, desc)
				}
				page.WriteString("\n")
			}
		}

		files[sp.Slug+".md"] = page.Bytes()
	}

	files["README.md"] = idx.Bytes()
	return files, nil
}

func main() {
	files, err := renderAllWikiFiles()
	if err != nil {
		fmt.Fprintf(os.Stderr, "gollm-wikigen: %v\n", err)
		os.Exit(1)
	}
	outDir := filepath.Join("..", "..", "wiki", "decision")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "gollm-wikigen: mkdir %s: %v\n", outDir, err)
		os.Exit(1)
	}
	for name, content := range files {
		p := filepath.Join(outDir, name)
		if err := os.WriteFile(p, content, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "gollm-wikigen: write %s: %v\n", p, err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s (%d bytes)\n", p, len(content))
	}
}
