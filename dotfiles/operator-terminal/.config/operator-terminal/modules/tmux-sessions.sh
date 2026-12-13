#!/bin/bash
# Tmux session awareness

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if command -v tmux &>/dev/null; then
    SESSIONS=$(tmux list-sessions 2>/dev/null | wc -l)
    if (( SESSIONS > 0 )); then
        ACTIVE=$(tmux list-sessions 2>/dev/null | grep attached | wc -l)
        printf '\033[0;36m[◫] Tmux:\033[0m %d sessions (%d attached)\n' "$SESSIONS" "$ACTIVE"
    fi
fi
