#!/bin/bash
# Network speed check (simplified)

# Get active interface
MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

IFACE=$(ip route | grep default | awk '{print $5}' | head -1)

if [[ -n "$IFACE" ]]; then
    # Check speed from ethtool (if available)
    if command -v ethtool &>/dev/null; then
        SPEED=$(ethtool "$IFACE" 2>/dev/null | grep Speed | awk '{print $2}')
        [[ -n "$SPEED" ]] && printf '\033[0;36m[≈] Network:\033[0m %s @ %s\n' "$(terminal_sanitize "$IFACE")" "$(terminal_sanitize "$SPEED")"
    fi
fi
