#!/bin/bash
# Git repository awareness (optimized)

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if git rev-parse --is-inside-work-tree &>/dev/null 2>&1; then
    REPO=$(basename -- "$(git rev-parse --show-toplevel)")
    BRANCH=$(git branch --show-current 2>/dev/null)

    if git diff --quiet 2>/dev/null && git diff --cached --quiet 2>/dev/null; then
        printf '\033[0;32m[✓] Git:\033[0m %s (%s) - clean\n' "$(terminal_sanitize "$REPO")" "$(terminal_sanitize "$BRANCH")"
    else
        printf '\033[0;33m[~] Git:\033[0m %s (%s) - changes\n' "$(terminal_sanitize "$REPO")" "$(terminal_sanitize "$BRANCH")"
    fi
fi
