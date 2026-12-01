#!/bin/bash
# Container Management — thin wrapper around the Go CLI (cmd/containerctl).
# The command surface and rationale live in docs/CONTAINER.md.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"

# go run needs the module directory, but WORK_DIR/EXPORT_DIR default to the
# caller's directory, so hand both to the CLI explicitly.
export NIGHTFORGE_ROOT="$REPO_ROOT"
export NIGHTFORGE_CALLER_DIR="$PWD"
export NIGHTFORGE_PROG="container.sh"

cd "$REPO_ROOT"
exec go run ./cmd/containerctl "$@"
