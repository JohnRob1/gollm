#!/bin/sh
# Install local tools and models without sudo, drivers, or system services.
set -eu

GO_VERSION="1.27.1"
GO_SHA256="63d339f0da5ab53635a56f2490a7984dfe12dfcff22ad749f63edaf590168445"
OLLAMA_VERSION="0.40.1"
OLLAMA_SHA256="a7aebbe3dd76ccf1351a56a3e57218ad4863cb5f9a9938c58de87a37555e355d"
OLLAYA_VERSION="0.18.0"

prefix="${GOLLM_PREFIX:-$HOME/.local}"
toolchain_dir="$prefix/share/gollm-toolchain"
state_dir="$prefix/share/gollm"
generator_url="${GOLLM_GENERATOR_URL:-http://127.0.0.1:11434}"
decision_url="${GOLLM_DECISION_URL:-http://127.0.0.1:11435}"

fail() {
    printf 'Error: %s\n' "$1" >&2
    exit 1
}

check_prerequisites() {
    if [ "$(uname -s)" != "Linux" ] || [ "$(uname -m)" != "x86_64" ]; then
        fail "This installer supports Linux x86_64 only."
    fi

    for tool in curl tar zstd sha256sum; do
        if ! command -v "$tool" >/dev/null 2>&1; then
            fail "Missing prerequisite: $tool"
        fi
    done
}

cleanup() {
    rm -f "$download_dir/go.tgz" \
        "$download_dir/ollama.tar.zst" \
        "$download_dir/ollaya-install.sh"
    rmdir "$download_dir"
}

verify_checksum() {
    printf '%s  %s\n' "$1" "$2" | sha256sum -c -
}

install_go() {
    if command -v go >/dev/null 2>&1; then
        installed_go=$(GOTOOLCHAIN=local go version 2>/dev/null || true)
        installed_go=${installed_go#go version }
        installed_go=${installed_go%% *}
        case "$installed_go" in
            go1.*)
                minor_version=${installed_go#go1.}
                minor_version=${minor_version%%.*}
                minor_version=${minor_version%%rc*}
                minor_version=${minor_version%%beta*}
                if [ "$minor_version" -ge 24 ] 2>/dev/null; then
                    return
                fi
                ;;
        esac
        printf 'Existing Go %s is too old; Go 1.24+ is required.\n' "$installed_go"
    fi

    printf 'Installing Go %s...\n' "$GO_VERSION"
    curl -fL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
        -o "$download_dir/go.tgz"
    verify_checksum "$GO_SHA256" "$download_dir/go.tgz"
    tar -xzf "$download_dir/go.tgz" -C "$toolchain_dir"
}

install_ollama() {
    if command -v ollama >/dev/null 2>&1; then
        return
    fi

    printf 'Installing Ollama %s...\n' "$OLLAMA_VERSION"
    curl -fL "https://github.com/ollama/ollama/releases/download/v${OLLAMA_VERSION}/ollama-linux-amd64.tar.zst" \
        -o "$download_dir/ollama.tar.zst"
    verify_checksum "$OLLAMA_SHA256" "$download_dir/ollama.tar.zst"
    tar --zstd -xf "$download_dir/ollama.tar.zst" -C "$prefix"
}

ollaya_matches_version() {
    if ! command -v ollaya >/dev/null 2>&1; then
        return 1
    fi
    ollaya --version 2>&1 | grep -Fq "$OLLAYA_VERSION"
}

install_ollaya() {
    if ollaya_matches_version; then
        return
    fi

    if command -v ollaya >/dev/null 2>&1; then
        printf 'Upgrading Ollaya to %s...\n' "$OLLAYA_VERSION"
    else
        printf 'Installing Ollaya %s...\n' "$OLLAYA_VERSION"
    fi
    curl -fL "https://raw.githubusercontent.com/ollaya-dev/ollaya/v${OLLAYA_VERSION}/scripts/install.sh" \
        -o "$download_dir/ollaya-install.sh"

    OLLAYA_VERSION="$OLLAYA_VERSION" \
        OLLAYA_INSTALL_DIR="$prefix" \
        OLLAYA_NO_SERVICE=1 \
        sh "$download_dir/ollaya-install.sh"
}

runtime_is_ready() {
    curl --max-time 3 -fsS "$1/api/version" >/dev/null 2>&1
}

start_ollama() {
    if runtime_is_ready "$generator_url"; then
        return
    fi

    if [ "$generator_url" != "http://127.0.0.1:11434" ]; then
        fail "Start your configured Ollama endpoint before installing models."
    fi

    printf 'Starting Ollama...\n'
    OLLAMA_HOST=127.0.0.1:11434 nohup ollama serve </dev/null \
        >"$state_dir/ollama.log" 2>&1 &
    printf '%s\n' "$!" >"$state_dir/ollama.pid"
}

start_ollaya() {
    if runtime_is_ready "$decision_url"; then
        return
    fi

    if [ "$decision_url" != "http://127.0.0.1:11435" ]; then
        fail "Start your configured Ollaya endpoint before installing models."
    fi

    printf 'Starting Ollaya...\n'
    OLLAYA_HOST=127.0.0.1:11435 nohup ollaya serve </dev/null \
        >"$state_dir/ollaya.log" 2>&1 &
    printf '%s\n' "$!" >"$state_dir/ollaya.pid"
}

wait_for_runtime() {
    attempts=0

    until runtime_is_ready "$1"; do
        attempts=$((attempts + 1))
        if [ "$attempts" -ge 30 ]; then
            fail "Runtime unavailable: $1. Check logs in $state_dir"
        fi
        sleep 1
    done
}

main() {
    cd "$(dirname "$0")/.."
    check_prerequisites

    mkdir -p "$prefix/bin" "$toolchain_dir" "$state_dir"
    export PATH="$prefix/bin:$toolchain_dir/go/bin:$PATH"

    download_dir=$(mktemp -d "${TMPDIR:-/tmp}/gollm-bootstrap.XXXXXX")
    trap cleanup EXIT

    install_go
    install_ollama
    install_ollaya

    start_ollama
    start_ollaya
    wait_for_runtime "$generator_url"
    wait_for_runtime "$decision_url"

    sh scripts/setup-models.sh

    cat <<EOF

Installed Go, Ollama, Ollaya, and both models.

Add tools to PATH:
  export PATH="$prefix/bin:$toolchain_dir/go/bin:\$PATH"
EOF
}

main "$@"
