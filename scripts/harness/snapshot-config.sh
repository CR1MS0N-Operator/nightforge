#!/usr/bin/env bash
set -euo pipefail

LABEL="${1:-baseline}"
SNAPSHOT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/snapshots"
NOW=$(date -u +%Y%m%dT%H%M%SZ)
TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
SNAPSHOT_NAME="${NOW}-${LABEL}"
SNAPSHOT_PATH="${SNAPSHOT_DIR}/${SNAPSHOT_NAME}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

mkdir -p "${SNAPSHOT_PATH}"

snapshot_file() {
    local src="$1"
    local rel="${2:-$1}"
    if [ -f "$src" ]; then
        local dirpart
        dirpart="${rel%/*}"
        if [ "$dirpart" != "$rel" ]; then
            mkdir -p "${SNAPSHOT_PATH}/${dirpart}"
        fi
        cp "$src" "${SNAPSHOT_PATH}/${rel}"
    fi
}

for f in hyprland.lua bindings.lua input.lua looknfeel.lua monitors.lua autostart.lua; do
    snapshot_file "${HOME}/.config/hypr/$f" "hypr/$f"
done
snapshot_file "${HOME}/.config/omarchy/shell.json" "omarchy/shell.json"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge}/AGENTS.md" "AGENTS.md"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge}/go.mod" "go.mod"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/tokens/current.json" "data/tokens.json"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/cost/pi-costs.json" "data/pi-costs.json"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures/failures.json" "data/failures.json"

go -C "$REPO_ROOT" run ./cmd/harness-pipeline snapshot-log "$TS" "$LABEL" "$SNAPSHOT_NAME" "$SNAPSHOT_DIR"

echo "Snapshot saved to ${SNAPSHOT_PATH}"
