#!/usr/bin/env bash
set -euo pipefail
umask 077

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export NIGHTFORGE_HARNESS_PY_LIB="$REPO_ROOT/scripts/harness"

LABEL="${1:-baseline}"
if [[ ! "$LABEL" =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$ ]]; then
  echo "Invalid snapshot label: $LABEL" >&2
  exit 2
fi
SNAPSHOT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/snapshots"
NOW=$(date -u +%Y%m%dT%H%M%SZ)
TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
SNAPSHOT_NAME="${NOW}-${LABEL}"
SNAPSHOT_PATH="${SNAPSHOT_DIR}/${SNAPSHOT_NAME}"
mkdir -p -- "${SNAPSHOT_PATH}"
chmod 700 "${SNAPSHOT_DIR}" "${SNAPSHOT_PATH}"

snapshot_file() {
    local src="$1"
    local rel="${2:-$1}"
    if [ -f "$src" ] && [ ! -L "$src" ]; then
        local dirpart
        dirpart="${rel%/*}"
        if [ "$dirpart" != "$rel" ]; then
            mkdir -p -- "${SNAPSHOT_PATH}/${dirpart}"
        fi
        cp -- "$src" "${SNAPSHOT_PATH}/${rel}"
    fi
}

for f in hyprland.lua bindings.lua input.lua looknfeel.lua monitors.lua autostart.lua; do
    snapshot_file "${HOME}/.config/hypr/$f" "hypr/$f"
done
snapshot_file "${HOME}/.config/omarchy/shell.json" "omarchy/shell.json"
snapshot_file "${REPO_ROOT}/AGENTS.md" "AGENTS.md"
snapshot_file "${REPO_ROOT}/go.mod" "go.mod"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/tokens/current.json" "data/tokens.json"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/cost/pi-costs.json" "data/pi-costs.json"
snapshot_file "${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures/failures.json" "data/failures.json"

python3 /dev/stdin "${TS}" "${LABEL}" "${SNAPSHOT_NAME}" "${SNAPSHOT_DIR}" << 'PYEOF'
import json, sys, os
sys.path.insert(0, os.environ["NIGHTFORGE_HARNESS_PY_LIB"])
from json_atomic import write_json_atomic

ts, label, name, sdir = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4]
logfile = os.path.join(sdir, 'snapshot-log.json')

log = {'snapshots': [], 'rollbacks': []}
try:
    with open(logfile) as f:
        log = json.load(f)
except (FileNotFoundError, json.JSONDecodeError):
    pass

log['snapshots'].append({'name': name, 'timestamp': ts, 'label': label, 'type': 'snapshot'})

write_json_atomic(logfile, log)

print(f'Snapshot {name} recorded')
PYEOF

echo "Snapshot saved to ${SNAPSHOT_PATH}"
