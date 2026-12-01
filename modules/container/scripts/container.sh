#!/bin/bash
# Container Management — thin wrapper around the Go CLI (cmd/containerctl).
# The command surface and rationale live in docs/CONTAINER.md.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

# WORK_DIR/EXPORT_DIR and relative import paths are resolved by the CLI
# against the caller's directory, never the repo root.
export NIGHTFORGE_ROOT="$REPO_ROOT"
export NIGHTFORGE_CALLER_DIR="$PWD"
export NIGHTFORGE_PROG="container.sh"

# Prefer `go run` so edits to cmd/containerctl take effect immediately.
# Air-gapped targets without a Go toolchain use a prebuilt binary instead:
#   go build -o bin/containerctl ./cmd/containerctl
# and copy it (plus this repo) to the target, or set NIGHTFORGE_CONTAINERCTL.
if command -v go >/dev/null 2>&1; then
    cd "$REPO_ROOT"
    exec go run ./cmd/containerctl "$@"
fi

if [[ -n "${NIGHTFORGE_CONTAINERCTL:-}" && -x "${NIGHTFORGE_CONTAINERCTL}" ]]; then
    exec "${NIGHTFORGE_CONTAINERCTL}" "$@"
fi
for candidate in "$REPO_ROOT/bin/containerctl" "$(command -v containerctl 2>/dev/null || true)"; do
    if [[ -n "$candidate" && -x "$candidate" ]]; then
        exec "$candidate" "$@"
    fi
done

echo "container.sh: no Go toolchain and no containerctl binary found." >&2
echo "Build one with: go build -o bin/containerctl ./cmd/containerctl" >&2
exit 127
