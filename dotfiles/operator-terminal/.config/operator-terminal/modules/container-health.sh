#!/bin/bash
# Enhanced container health monitoring

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if command -v podman &>/dev/null; then
    RUNNING=$(podman ps --format "{{.Names}}" 2>/dev/null | wc -l)
    TOTAL=$(podman ps -a --format "{{.Names}}" 2>/dev/null | wc -l)

    if (( RUNNING > 0 )); then
        CONTAINERS=$(podman ps --format "{{.Names}}" 2>/dev/null | tr '\n' ', ' | sed 's/,$//')
        printf '\033[0;32m[✓] Containers:\033[0m %d/%d running (%s)\n' "$RUNNING" "$TOTAL" "$(terminal_sanitize "$CONTAINERS")"
    elif (( TOTAL > 0 )); then
        printf '\033[0;33m[~] Containers:\033[0m 0/%d running (all stopped)\n' "$TOTAL"
    fi
fi
