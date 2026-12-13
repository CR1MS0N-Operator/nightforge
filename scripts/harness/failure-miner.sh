#!/usr/bin/env bash
set -euo pipefail

# L4 Failure Mining — reads Pi session data, classifies failures, outputs structured report.
# Run: scripts/harness/failure-miner.sh
# Output: data/failures/failures.json

OUT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures"
PI_DATA="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/cost/pi-costs.json"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

mkdir -p "$OUT_DIR"

if [ ! -f "$PI_DATA" ]; then
  echo '{"failures":[],"categories":[],"total_failures":0,"last_updated":"'"$NOW"'"}' > "$OUT_DIR/failures.json"
  echo "No Pi session data available"
  exit 0
fi

go -C "$REPO_ROOT" run ./cmd/harness-pipeline mine-failures "$PI_DATA" "$OUT_DIR" "$NOW" || true
