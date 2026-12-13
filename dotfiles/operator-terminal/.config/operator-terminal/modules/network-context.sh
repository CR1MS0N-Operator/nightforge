#!/bin/bash
# Network context detection

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

IP=$(ip route get 1.1.1.1 2>/dev/null | awk '{print $7}' | head -1)

if [[ -n "$IP" ]]; then
    if [[ "$IP" == 10.10.* ]]; then
        printf '\033[0;33m[!] Network:\033[0m HTB Lab (%s)\n' "$(terminal_sanitize "$IP")"
    elif [[ "$IP" == 10.* ]]; then
        printf '\033[0;33m[!] Network:\033[0m Internal (%s)\n' "$(terminal_sanitize "$IP")"
    elif [[ "$IP" == 192.168.* ]]; then
        printf '\033[0;36m[~] Network:\033[0m Local Lab (%s)\n' "$(terminal_sanitize "$IP")"
    fi
fi
