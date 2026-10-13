#!/bin/sh
# Start the installed local decision server without downloading tools or models.
set -eu

prefix="${GOLLM_PREFIX:-$HOME/.local}"
state_dir="$prefix/share/gollm"
decision_url="${GOLLM_DECISION_URL:-http://127.0.0.1:11435}"
export PATH="$prefix/bin:$PATH"

ready() {
    curl --max-time 3 -fsS "$decision_url/api/version" >/dev/null 2>&1
}

if ready; then
    printf 'Ollaya is ready at %s\n' "$decision_url"
    exit 0
fi
if [ "$decision_url" != "http://127.0.0.1:11435" ]; then
    printf 'Start your configured Ollaya endpoint: %s\n' "$decision_url" >&2
    exit 1
fi
if ! command -v ollaya >/dev/null 2>&1; then
    printf 'Ollaya is not installed. Run sh scripts/bootstrap-linux.sh\n' >&2
    exit 1
fi

mkdir -p "$state_dir"
printf 'Starting Ollaya...\n'
if command -v setsid >/dev/null 2>&1; then
    OLLAYA_HOST=127.0.0.1:11435 nohup setsid ollaya serve </dev/null >"$state_dir/ollaya.log" 2>&1 &
else
    OLLAYA_HOST=127.0.0.1:11435 nohup ollaya serve </dev/null >"$state_dir/ollaya.log" 2>&1 &
fi
printf '%s\n' "$!" >"$state_dir/ollaya.pid"
attempts=0
until ready; do
    attempts=$((attempts + 1))
    if [ "$attempts" -ge 30 ]; then
        printf 'Ollaya did not start. Check %s/ollaya.log\n' "$state_dir" >&2
        exit 1
    fi
    sleep 1
done
printf 'Ollaya is ready at %s\n' "$decision_url"
