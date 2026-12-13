#!/bin/bash
# Obsidian vault status — azrael-vault

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

VAULT_PATH="$HOME/Documents/azrael-vault"

if [[ -d "$VAULT_PATH" ]]; then
    NOTE_COUNT=$(find "$VAULT_PATH" -name "*.md" -not -path "*/\.*" 2>/dev/null | wc -l)

    # Daily log path uses new hybrid PARA structure
    DAILY_NOTE=$(find "$VAULT_PATH/00-Operator-Log" -name "*.md" -type f \
        -printf '%T@ %p\n' 2>/dev/null | sort -n | tail -1 | awk '{print $2}' | \
        xargs -r basename 2>/dev/null)

    if [[ -n "$DAILY_NOTE" ]]; then
        printf '\033[0;35m[📓] Obsidian:\033[0m %d notes (latest: %s)\n' "$NOTE_COUNT" "$(terminal_sanitize "${DAILY_NOTE%.md}")"
    else
        printf '\033[0;35m[📓] Obsidian:\033[0m %d notes\n' "$NOTE_COUNT"
    fi
fi
