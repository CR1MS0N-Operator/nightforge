#!/usr/bin/env bash
set -euo pipefail

# L7 Rollback — records a rollback event. Does not actually restore.
# Run: scripts/harness/rollback.sh <snapshot-name> [reason]

SNAPSHOT_NAME="${1:-}"
REASON="${2:-manual rollback}"
LOG_FILE="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/snapshots/snapshot-log.json"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

if [ -z "$SNAPSHOT_NAME" ]; then
    echo "Usage: $0 <snapshot-name> [reason]"
    echo "Available snapshots:"
    go -C "$REPO_ROOT" run ./cmd/harness-pipeline list-snapshots "$LOG_FILE" 2>/dev/null
    exit 1
fi

mkdir -p "$(dirname "$LOG_FILE")"

go -C "$REPO_ROOT" run ./cmd/harness-pipeline rollback-log "$SNAPSHOT_NAME" "$REASON" "$NOW" "$LOG_FILE" || true
