#!/bin/bash
# Target tracking for active engagements

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if [[ -f "$HOME/engage/current/.target" ]]; then
    TARGET=$(cat "$HOME/engage/current/.target")
    printf '\033[0;31m[🎯] Target:\033[0m %s\n' "$(terminal_sanitize "$TARGET")"
fi
