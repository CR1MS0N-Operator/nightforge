#!/usr/bin/env bash
set -euo pipefail

SESSION_DIR="$HOME/.omp/agent/sessions"
OUT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/cost"
OUT_SESSIONS="$OUT_DIR/pi-costs.json"
OUT_DAILY="$OUT_DIR/pi-costs-daily.json"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

mkdir -p "$OUT_DIR"

go -C "$REPO_ROOT" run ./cmd/harness-pipeline parse-sessions "$SESSION_DIR" "$OUT_SESSIONS" "$OUT_DAILY" "$NOW" || true
