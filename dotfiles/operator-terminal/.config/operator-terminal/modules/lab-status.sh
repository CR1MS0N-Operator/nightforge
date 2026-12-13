#!/bin/bash
# Lab infrastructure detection

# Check Proxmox VMs (if configured)
MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if command -v pvesh &>/dev/null; then
    RUNNING_VMS=$(pvesh get /cluster/resources --type vm 2>/dev/null | grep running | wc -l)
    if (( RUNNING_VMS > 0 )); then
        printf '\033[0;32m[✓] Lab:\033[0m %d Proxmox VMs running\n' "$RUNNING_VMS"
    fi
fi

# Future: Check Ludus
# if command -v ludus &>/dev/null; then
#     ludus status
# fi
