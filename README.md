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
)

ctx := context.Background()
probability, err := decision.Noul(ctx, "Please refund my payment.", "The customer requests a refund.")

choice, err := decision.Choice(ctx, "Please refund my payment.", "Route this request.",
    decision.Option{Label: "billing", Description: "Payments and refunds"},
    decision.Option{Label: "technical", Description: "Product troubleshooting"},
)

score, err := decision.Score(ctx, "Please refund my payment.", "Rate the urgency.",
    "low", "medium", "high",
)
```

Here `ctx` is a `context.Context`; check each returned `err` before using its result.
For a complete runnable example, see [`examples/http/main.go`](examples/http/main.go).

| Call | Result |
|---|---|
| `Choice(ctx, state, instructions, options...)` | `ChoiceResult`: selected label, confidence, ordered probabilities |
| `Score(ctx, state, instructions, levels...)` | `ScoreResult`: expected zero-based level, confidence, levels and probabilities |
| `Noul(ctx, state, statement)` | `Probability`: probability the statement is true, **not a boolean** |

Calls block until the HTTP response or an error. Use ordinary Go goroutines for
concurrency, and `context.WithTimeout` / cancellation to bound requests. There is
no model initialization, `Task`, `Await`, or `Close`.

Choice needs at least two unique, nonempty labels; Score needs at least two ordered
levels. Provider-specific limits still apply. Invalid probability distributions are
errors. Choice/Score confidence is normalized top probability, not a correctness
guarantee. System One's four-decimal distributions are normalized within their
rounding bound, and a server-selected label is preserved when rounded values tie.

## Configuration

Configuration is read from environment variables on each call, never passed in code.
Unset or empty variables use these defaults:

| Variable | Default | Purpose |
|---|---|---|
| `GOLLM_HTTP_ENDPOINT` | `http://127.0.0.1:11435/v1/systemone` | Full HTTP endpoint URL |
| `GOLLM_HTTP_MODEL` | `laya:en` | Model name |
| `GOLLM_HTTP_PROTOCOL` | `systemone` | `systemone` for Ollaya/llama.cpp typed decisions; `chat` for OpenAI-compatible chat completions |
| `GOLLM_API_KEY` | empty | Optional Bearer API key |

The `chat` protocol requests a strict JSON schema; the endpoint must support
`response_format=json_schema`. Chat-model probabilities are self-reported estimates,
**not calibrated decision-model probabilities**. Format validation does not ensure accuracy.

The HTTP timeout is 60 seconds; a shorter context deadline takes precedence.
Redirects and automatic retries are disabled. Response bodies are capped at 4 MiB.
HTTP errors expose the status code without echoing sensitive response bodies.
Model residency and context limits are the server's responsibility.

Hosted requests send your data to the provider and may incur API charges. A chat
subscription may not include API access. Use HTTPS remotely and keep credentials
out of source control.

## Run

```sh
# Default: running local Ollaya with laya:en.
go run ./examples/http

# Local chat model; use a hosted URL/model/API key the same way.
GOLLM_HTTP_PROTOCOL=chat \
GOLLM_HTTP_ENDPOINT=http://127.0.0.1:11434/v1/chat/completions \
GOLLM_HTTP_MODEL=qwen3:0.6b \
go run ./examples/http
```

## Test and check

These commands use mock HTTP servers only: no models, credentials, or hosted calls.

```sh
go test -race ./...
go vet ./...
go test -race -count=20 ./decision
CGO_ENABLED=0 go test ./...
sh -n scripts/bootstrap-linux.sh scripts/setup-models.sh scripts/doctor.sh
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
