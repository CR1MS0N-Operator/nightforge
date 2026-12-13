#!/bin/bash
# Podman container status

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if command -v podman &>/dev/null; then
    RUNNING=$(podman ps --format "{{.Names}}" 2>/dev/null | wc -l)
    if (( RUNNING > 0 )); then
        CONTAINERS=$(podman ps --format "{{.Names}}" 2>/dev/null | tr '\n' ', ' | sed 's/,$//')
        printf '\033[0;32m[✓] Containers:\033[0m %d running (%s)\n' "$RUNNING" "$(terminal_sanitize "$CONTAINERS")"
    fi
fi
