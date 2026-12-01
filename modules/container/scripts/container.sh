#!/bin/bash
# Thin wrapper around the Go CLI (cmd/containerctl).
# The command surface and rationale live in docs/CONTAINER.md.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

# WORK_DIR/EXPORT_DIR and relative import paths are resolved by the CLI
# against the caller's directory, never the repo root.
export NIGHTFORGE_ROOT="$REPO_ROOT"
export NIGHTFORGE_CALLER_DIR="$PWD"
export NIGHTFORGE_PROG="container.sh"

# An explicit binary override always wins (handy on air-gapped targets).
if [[ -n "${NIGHTFORGE_CONTAINERCTL:-}" && -x "${NIGHTFORGE_CONTAINERCTL}" ]]; then
    exec "${NIGHTFORGE_CONTAINERCTL}" "$@"
fi

# With a working Go toolchain, build the CLI and exec the binary directly so
# exit codes pass through unchanged (`go run` would mask them as 1). If the
# build fails — e.g. an older Go on an offline target — fall back to a
# prebuilt binary.
if command -v go >/dev/null 2>&1; then
    cd "$REPO_ROOT"
    DEV_BIN="$REPO_ROOT/bin/.containerctl-dev"
    mkdir -p "$REPO_ROOT/bin"
    if go build -o "$DEV_BIN" ./cmd/containerctl 2>/dev/null; then
        exec "$DEV_BIN" "$@"
    fi
    echo "container.sh: go build failed; falling back to a prebuilt containerctl" >&2
fi

for candidate in "$REPO_ROOT/bin/containerctl" "$(command -v containerctl 2>/dev/null || true)"; do
    if [[ -n "$candidate" && -x "$candidate" ]]; then
        exec "$candidate" "$@"
    fi
done

echo "container.sh: no working Go toolchain and no containerctl binary found." >&2
echo "Build one with: go build -o bin/containerctl ./cmd/containerctl" >&2
exit 127
