# gollm

Small, typed Go calls for **Choice**, **Score**, and **Noul**, using HTTP only.
Go 1.24+ and the standard library are all you need. No compiler/DSL, native bridge,
model loader, worker pool, queue, or shutdown lifecycle.

## Use

Local **Laya English** is the default. Start Ollaya with `laya:en` available, then call:

```go
import (
    "context"
    "gollm/decision"
    . "gollm/decision/choice"
    . "gollm/decision/score"
    . "gollm/decision/noul"
)

ctx := context.Background()
probability, err := Noul(ctx, "Please refund my payment.", "The customer requests a refund.")

selection, err := Choice(ctx, "Please refund my payment.", "Route this request.",
    decision.Option{Label: "billing", Description: "Payments and refunds"},
    decision.Option{Label: "technical", Description: "Product troubleshooting"},
)

rating, err := Score(ctx, "Please refund my payment.", "Rate the urgency.",
    "low", "medium", "high",
)
```

Decision results implement `fmt.Stringer`: use `fmt.Println(result)` or
`result.String()` for aligned Choice/Score summaries with probabilities shown as
percentages. The example also reports the elapsed time of each call in milliseconds.

Each primitive package exports only its named function. Dot imports allow
`Noul(...)`, `Choice(...)`, and `Score(...)` directly; shared types such as
`decision.Option` live in `gollm/decision`. Ordinary imports also work with
`noul.Noul(...)`, `choice.Choice(...)`, and `score.Score(...)`.

Here `ctx` is a `context.Context`; check each returned `err` before using its result.
For a complete runnable example, see [`examples/decisions/main.go`](examples/decisions/main.go).

| Call | Result |
|---|---|
| `Choice(ctx, state, instructions, options...)` | `decision.ChoiceResult`: selected label, confidence, ordered probabilities |
| `Score(ctx, state, instructions, levels...)` | `decision.ScoreResult`: expected zero-based level, confidence, levels and probabilities |
| `Noul(ctx, state, statement)` | `decision.Probability`: probability the statement is true, **not a boolean** |

Each primitive delegates to a type-specific codec in `internal/choice`,
`internal/score`, or `internal/noul`. Single calls and batches share those codecs.
HTTP transport and probability validation live in `internal/systemone`. This iteration
supports System One trained models only.

Calls block until the HTTP response or an error. Use ordinary Go goroutines for
concurrency, and `context.WithTimeout` / cancellation to bound requests. There is
no model initialization, `Task`, `Await`, or `Close`.

Choice needs at least two unique, nonempty labels; Score needs at least two ordered
levels. Provider-specific limits still apply. Invalid probability distributions are
errors. Choice/Score confidence is normalized top probability, not a correctness
guarantee. System One's four-decimal distributions are normalized within their
rounding bound, and a server-selected label is preserved when rounded values tie.

Score levels describe a scale from lowest to highest, with equal spacing. For
`"low", "medium", "high"`, the positions are `0`, `1`, and `2`. `decision.ScoreResult.Value`
is the probability-weighted average of those positions: probabilities
`[0.2, 0.3, 0.5]` produce `0*0.2 + 1*0.3 + 2*0.5 = 1.3`. The value can be
fractional and ranges from `0` to `len(levels)-1`. The result's levels and
probabilities stay in the caller's order.

## Batch independent decisions

Use `gollm/decision/handler` to execute independent decisions about **one shared state**
in one HTTP request. Pass typed requests to `handler.Handle`:

```go
var probability decision.Probability
var selection decision.ChoiceResult
var rating decision.ScoreResult
if err := handler.Handle(ctx, "I was charged twice. Please refund me.",
    handler.Noul(&probability, "The customer asks for money back."),
    handler.Choice(&selection, "Route this request.",
        decision.Option{Label: "billing", Description: "Payments and refunds"},
        decision.Option{Label: "technical", Description: "Product troubleshooting"},
    ),
    handler.Score(&rating, "Rate the urgency.", "low", "medium", "high"),
); err != nil {
    return err
}
// All three results are now populated.
```

Import `"gollm/decision/handler"` alongside `context` and `gollm/decision`.
The handler accepts 1–256 decisions. Request constructors copy inputs and do not
send HTTP requests. `Handle` validates the whole group, sends once, and populates
all destinations only after every answer validates. Invalid input and nil
result destinations fail before sending. Failed requests and invalid answers
leave destinations unchanged. Single calls and the handler share the same codecs.

Requests may be reused by passing them to `Handle` again with another state.
Use distinct destinations for concurrent calls. Pass only independent decisions:
if a later request needs an earlier result, make another handler call.
Model context and option limits still apply; combining questions with different
states requires a different batching protocol. Speedup depends on question count,
input lengths, model, and hardware.

[`examples/batching/main.go`](examples/batching/main.go) compares three serial calls
with one mixed batch and prints their elapsed times.

## Configuration

Configuration is read from environment variables on each call, never passed in code.
Unset or empty variables use these defaults:

| Variable | Default | Purpose |
|---|---|---|
| `GOLLM_HTTP_ENDPOINT` | `http://127.0.0.1:11435/v1/systemone` | Full HTTP endpoint URL |
| `GOLLM_HTTP_MODEL` | `laya:en` | Model name |
| `GOLLM_API_KEY` | empty | Optional Bearer API key |

The HTTP timeout is 60 seconds; a shorter context deadline takes precedence.
Redirects and automatic retries are disabled. Response bodies are capped at 4 MiB.
HTTP errors expose the status code without echoing sensitive response bodies.
Model residency and context limits are the server's responsibility.

Remote System One endpoints send your data to the provider and may incur API
charges. Use HTTPS remotely and keep credentials out of source control.

## Run

```sh
# Default: running local Ollaya with laya:en.
go run ./examples/decisions

# Compare serial and batched decisions over the same state.
go run ./examples/batching
```

## Test and check

These commands use mock HTTP servers only: no models, credentials, or hosted calls.

```sh
go test -race ./...
go vet ./...
go test -race -count=20 ./...
CGO_ENABLED=0 go test ./...
sh -n scripts/*.sh
git diff --check
```

## Optional local setup

Skip this section if your server is already running or you use a hosted API.

```sh
# Install tools, start local servers, and download models. Review before running.
sh scripts/bootstrap-linux.sh

# Download models into already running Ollama/Ollaya servers.
sh scripts/setup-models.sh

# Read-only checks of local tools and servers.
sh scripts/doctor.sh
```

After a reboot, restart the installed decision server without downloading anything:

```sh
sh scripts/start-ollaya.sh
go run ./examples/batching
```

The restart script reuses a responding server and records logs in
`~/.local/share/gollm/ollaya.log`. `connection refused` at port 11435 means the
server is not listening; starting it is required before making decisions.

The installer installs Go, Ollama, Ollaya, Qwen3 0.6B, and Laya English under
`~/.local` on Linux x86_64/glibc 2.38+, without sudo or system services.
Prerequisites: `curl`, `tar`, `zstd`, and `sha256sum`.

Add tools to PATH:

```sh
export PATH="$HOME/.local/bin:$HOME/.local/share/gollm-toolchain/go/bin:$PATH"
```

After reboot, start `ollama serve` / `ollaya serve` or rerun the installer.
Installer variables are separate from the library's HTTP configuration:

| Variable | Default |
|---|---|
| `GOLLM_PREFIX` | `$HOME/.local` |
| `GOLLM_GENERATOR_MODEL` | `qwen3:0.6b` |
| `GOLLM_DECISION_MODEL` | `laya:en` |
| `GOLLM_GENERATOR_URL` | `http://127.0.0.1:11434` |
| `GOLLM_DECISION_URL` | `http://127.0.0.1:11435` |
