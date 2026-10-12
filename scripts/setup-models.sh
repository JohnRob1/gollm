#!/bin/sh
# Download models using separately installed, running Ollama and Ollaya runtimes.
set -eu

prefix="${GOLLM_PREFIX:-$HOME/.local}"
generator_url="${GOLLM_GENERATOR_URL:-http://127.0.0.1:11434}"
decision_url="${GOLLM_DECISION_URL:-http://127.0.0.1:11435}"
generator_model="${GOLLM_GENERATOR_MODEL:-qwen3:0.6b}"
decision_model="${GOLLM_DECISION_MODEL:-laya:en}"

export PATH="$prefix/bin:$PATH"

if ! command -v ollama >/dev/null 2>&1; then
    printf 'Install Ollama: https://ollama.com/download\n' >&2
    exit 1
fi

if ! command -v ollaya >/dev/null 2>&1; then
    printf 'Install Ollaya: https://ollaya.dev/docs\n' >&2
    exit 1
fi

printf 'Downloading generation model: %s\n' "$generator_model"
OLLAMA_HOST="$generator_url" ollama pull "$generator_model"

printf 'Downloading decision model: %s\n' "$decision_model"
OLLAYA_HOST="$decision_url" ollaya pull "$decision_model"
