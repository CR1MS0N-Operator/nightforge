#!/bin/bash
# MITRE ATT&CK technique logger

# Only show if in engagement
MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

ENGAGE_ROOT="$HOME/engage"
if [[ "$PWD" == "$ENGAGE_ROOT"/* ]]; then
    MITRE_LOG="$PWD/mitre.log"

    if [[ -f "$MITRE_LOG" ]]; then
        LAST_TECHNIQUE=$(tail -1 "$MITRE_LOG" | awk '{print $3}')
        COUNT=$(wc -l < "$MITRE_LOG")
        printf '\033[0;35m[⚔] MITRE:\033[0m %d techniques logged (last: %s)\n' "$COUNT" "$(terminal_sanitize "$LAST_TECHNIQUE")"
    fi
fi
