#!/bin/sh
# Read-only diagnostics; do not start daemons or load models.
set -u

prefix="${GOLLM_PREFIX:-$HOME/.local}"
generator_url="${GOLLM_GENERATOR_URL:-http://127.0.0.1:11434}"
decision_url="${GOLLM_DECISION_URL:-http://127.0.0.1:11435}"

export PATH="$prefix/bin:$prefix/share/gollm-toolchain/go/bin:$PATH"

printf 'Installed tools\n'
for tool in go ollama ollaya; do
    if command -v "$tool" >/dev/null 2>&1; then
        command -v "$tool"
    else
        printf '%s: not installed\n' "$tool"
    fi
done

printf '\nTool versions\n'
if command -v go >/dev/null 2>&1; then
    go version 2>&1 || true
fi
if command -v ollama >/dev/null 2>&1; then
    ollama --version 2>&1 || true
fi
if command -v ollaya >/dev/null 2>&1; then
    ollaya --version 2>&1 || true
fi

printf '\nOllama server version\n'
curl --max-time 3 -fsS "$generator_url/api/version" || true

printf '\n\nOllama loaded models\n'
curl --max-time 3 -fsS "$generator_url/api/ps" || true

printf '\n\nOllaya server version\n'
curl --max-time 3 -fsS "$decision_url/api/version" || true

printf '\n\nOllaya loaded models\n'
curl --max-time 3 -fsS "$decision_url/api/ps" || true
printf '\n'

if command -v nvidia-smi >/dev/null 2>&1; then
    printf '\nNVIDIA GPU\n'
    nvidia-smi
fi
