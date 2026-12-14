#!/bin/bash
# Custom contextual banner at bottom

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

printf '\n'

# Check for engagement context
if [[ -n "$OFFSEC_CURRENT_ENGAGEMENT" ]]; then
    printf '\033[0;31m╔════════════════════════════════════════╗\033[0m\n'
    printf '\033[0;31m║\033[0m \033[0;33m⚡ ACTIVE ENGAGEMENT: %s\033[0m\n' "$(terminal_sanitize "$OFFSEC_CURRENT_ENGAGEMENT")"

    # Check for OPSEC mode
    if [[ -f "$HOME/engage/current/.opsec" ]]; then
        printf '\033[0;31m║\033[0m \033[0;31m⚠  OPSEC MODE ENABLED\033[0m\n'
    fi

    printf '\033[0;31m╚════════════════════════════════════════╝\033[0m\n'
fi

# Random tip/reminder (10% chance)
if (( RANDOM % 10 == 0 )); then
    TIPS=(
        "Remember to log MITRE techniques (mitre log)"
        "Check container status before pivoting (podman ps)"
        "Document findings in Obsidian vault"
        "Verify VPN before starting scans"
        "Clean up containers after testing (cleanup.sh)"
    )
    TIP="${TIPS[$((RANDOM % ${#TIPS[@]}))]}"
    printf '\033[0;36m💡 Tip: %s\033[0m\n' "$TIP"
fi
