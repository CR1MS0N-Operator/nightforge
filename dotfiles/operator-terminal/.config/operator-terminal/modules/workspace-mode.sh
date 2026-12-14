#!/bin/bash
# Detect special workspace modes

MODULE_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../terminal-output-lib.sh
source "$MODULE_DIR/../terminal-output-lib.sh"

if [[ -f ".exploitdev" ]] || [[ "$PWD" == *"/exploitdev"* ]] || [[ "$PWD" == *"/research"* ]]; then
    printf '\033[1;31m[⚠] MODE:\033[0m Exploit Development\n'
elif [[ "$PWD" == *"/engage/"* ]]; then
    ENGAGEMENT=$(basename -- "$PWD")
    printf '\033[1;33m[!] ENGAGEMENT:\033[0m %s\n' "$(terminal_sanitize "$ENGAGEMENT")"
fi
