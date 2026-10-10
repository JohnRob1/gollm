# gollm

Minimal Go building blocks for language-level decisions: **Choice**, **Score**, **Noul**,
and asynchronous **Infer / Await**. The language syntax/compiler is not implemented yet.

Only Go 1.24+ and its standard library are required. All inference uses HTTP.
There is no native bridge, model loader, worker pool, queue, or shutdown lifecycle.

## API

```go
model, err := decision.OpenHTTP(decision.HTTPConfig{
    Endpoint: "http://127.0.0.1:11435/v1/systemone",
    Model:    "laya:en",
})
if err != nil { return err }

ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
defer cancel()
task, err := model.Infer(ctx, "Please refund my payment.", decision.NoulQuestion{
    Instructions: "The customer requests a refund.",
})
if err != nil { return err }
answer, err := task.Await(ctx)
if err != nil { return err }
probability := answer.(decision.Noul).Probability
```

| Question | Result |
|---|---|
| `ChoiceQuestion{Instructions, Options}` | Selected label and ordered probabilities |
| `ScoreQuestion{Instructions, Levels}` | Expected zero-based level and probabilities |
| `NoulQuestion{Instructions}` | Probability the statement is true, not a boolean |

Choice needs at least two unique labels; Score needs at least two ordered levels.
Provider-specific limits still apply. Invalid probability distributions are errors.
Choice/Score confidence is normalized top probability, not a correctness guarantee.
System One's four-decimal distributions are normalized within their rounding bound,
and a server-selected Choice label is preserved even when rounded values tie.

`Infer` copies the question and starts one goroutine per request. Its context cancels HTTP
I/O; `Await`'s context only cancels waiting. Repeated awaits reuse the result. There is no
`Close`: use request contexts, and limit concurrency in the caller if needed.

## Swap models

Configure the full endpoint URL, model name, and optional Bearer `APIKey`:

- **Typed-decision API:** default `SystemOneAdapter{}`; Ollaya/llama.cpp `/v1/systemone`.
- **Chat API:** `ChatAdapter{JSONSchema: true}`; Ollama/OpenAI-compatible chat completions.
  Use `JSONMode: true` instead if the provider only supports JSON-object mode, or
  `ChatAdapter{}` if it supports neither format.
- **Other HTTP protocols:** implement the two-method `HTTPAdapter` interface.
  `Headers` supports provider-specific authentication; `Client` supports custom transport/timeouts.
  `Decode` returns a `Prediction` with ordered probabilities and an optional selected Choice label.

Chat-model probabilities are self-reported estimates, **not calibrated probabilities**.
Output validation/schema constrains format, not accuracy. Hosted requests send your data to
the provider and may incur API charges. A chat subscription may not include API access.
Use HTTPS remotely and keep credentials out of source control.

The default timeout is 60 seconds. Redirects and automatic retries are disabled. Response
bodies are capped at 4 MiB; HTTP errors expose status without echoing sensitive bodies.
Model residency and context limits are the server's responsibility.

## Run

```sh
go run ./examples/http # Running local Ollaya, laya:en.

# Swap to a local chat model; use a hosted URL/model/API key the same way.
GOLLM_HTTP_PROTOCOL=chat \
GOLLM_HTTP_ENDPOINT=http://127.0.0.1:11434/v1/chat/completions \
GOLLM_HTTP_MODEL=qwen3:0.6b \
go run ./examples/http

make test  # Mock HTTP tests and Go vet; no models or credentials.
```

## Optional local setup

`sh scripts/bootstrap-linux.sh` installs Go, Ollama, Ollaya, Qwen3 0.6B, and Laya English
under `~/.local` on Linux x86_64/glibc 2.38+, without sudo or system services. It starts
local servers and downloads models; review it before running. Skip it for hosted APIs.

Add `~/.local/bin` and `~/.local/share/gollm-toolchain/go/bin` to PATH. After reboot,
start `ollama serve` / `ollaya serve` or rerun the installer. `scripts/doctor.sh` checks local
tools/servers; `scripts/setup-models.sh` downloads models into already running servers.
Installer settings: `GOLLM_PREFIX`, `GOLLM_GENERATOR_MODEL`, `GOLLM_DECISION_MODEL`,
`GOLLM_GENERATOR_URL`, `GOLLM_DECISION_URL`. The example separately uses
`GOLLM_HTTP_PROTOCOL`, `GOLLM_HTTP_ENDPOINT`, `GOLLM_HTTP_MODEL`, and `GOLLM_API_KEY`.
