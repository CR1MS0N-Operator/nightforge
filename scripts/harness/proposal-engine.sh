#!/usr/bin/env bash
set -euo pipefail

# L5 Proposal Engine — reads failure data, generates improvement proposals.
# Run: scripts/harness/proposal-engine.sh
# Output: data/proposals/proposals.json

FAILURES="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures/failures.json"
OUT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/proposals"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

mkdir -p "$OUT_DIR"

if [ ! -f "$FAILURES" ]; then
  echo '{"proposals":[],"total_proposals":0,"last_updated":"'"$NOW"'"}' > "$OUT_DIR/proposals.json"
  exit 0
fi

go -C "$REPO_ROOT" run ./cmd/harness-pipeline propose "$FAILURES" "$OUT_DIR" "$NOW" || true
