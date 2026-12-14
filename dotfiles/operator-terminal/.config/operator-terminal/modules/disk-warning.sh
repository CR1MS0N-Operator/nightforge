#!/bin/bash
# Warn if disk space critical

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

HOME_USAGE=$(df -h /home | awk 'NR==2 {print $5}' | sed 's/%//')
ROOT_USAGE=$(df -h / | awk 'NR==2 {print $5}' | sed 's/%//')

if (( HOME_USAGE > 80 )); then
    printf '\033[0;31m[⚠] Disk:\033[0m /home at %d%% (clean up loot/screenshots)\n' "$HOME_USAGE"
elif (( ROOT_USAGE > 80 )); then
    printf '\033[0;31m[⚠] Disk:\033[0m / at %d%% (clear package cache)\n' "$ROOT_USAGE"
fi
