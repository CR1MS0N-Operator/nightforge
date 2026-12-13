#!/usr/bin/env bash
set -euo pipefail

# L6 Validation Gate — evaluates proposals against gate rules.
# Run: scripts/harness/gate-check.sh
# Output: data/gates/gates.json

PROPOSALS="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/proposals/proposals.json"
FAILURES="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures/failures.json"
OUT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/gates"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

mkdir -p "$OUT_DIR"

go -C "$REPO_ROOT" run ./cmd/harness-pipeline gate-check "$PROPOSALS" "$FAILURES" "$OUT_DIR" "$NOW" || true
