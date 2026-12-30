#!/bin/bash
# Engagement context detection

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

ENGAGE_ROOT="$HOME/engage"

# Check if in engagement directory
if [[ "$PWD" == "$ENGAGE_ROOT"/* ]]; then
    local_pwd="${PWD#"$ENGAGE_ROOT"/}"
    ENGAGEMENT="${local_pwd%%/*}"

    # Check if it's current symlink
    if [[ -L "$ENGAGE_ROOT/current" ]]; then
        CURRENT=$(basename -- "$(readlink "$ENGAGE_ROOT/current")")
        if [[ "$ENGAGEMENT" == "$CURRENT" ]]; then
            printf '\033[1;33m[⚡] ENGAGEMENT:\033[0m %s (active)\n' "$(terminal_sanitize "$ENGAGEMENT")"
        else
            printf '\033[0;33m[~] ENGAGEMENT:\033[0m %s (archived)\n' "$(terminal_sanitize "$ENGAGEMENT")"
        fi
    else
        printf '\033[0;33m[~] ENGAGEMENT:\033[0m %s\n' "$(terminal_sanitize "$ENGAGEMENT")"
    fi

    # Check for engagement metadata. .target is the canonical raw value;
    # .engagement is legacy shell-quoted KEY=value metadata.
    TARGET=""
    if [[ -f ".target" ]]; then
        IFS= read -r TARGET < ".target" || true
    elif [[ -f ".engagement" ]]; then
        TARGET=$(grep "^TARGET=" ".engagement" | cut -d'=' -f2)
    fi
    [[ -n "$TARGET" ]] && printf '\033[0;36m[→] Target:\033[0m %s\n' "$(terminal_sanitize "$TARGET")"
fi
