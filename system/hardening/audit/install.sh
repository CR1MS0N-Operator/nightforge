#!/usr/bin/env bash
# Install the host-specific NightForge audit rules after rendering {{HOME}}.
set -euo pipefail
umask 077

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
HOME_DIR="${1:-$HOME}"

if [[ ! "$HOME_DIR" =~ ^/[^/].* ]] || [[ ! -d "$HOME_DIR" ]]; then
    echo "Invalid home directory for audit rules: $HOME_DIR" >&2
    exit 2
fi
if [[ "$HOME_DIR" == *'\'* || "$HOME_DIR" =~ [[:space:]] ]]; then
    echo "Home directory contains unsupported characters" >&2
    exit 2
fi

rendered="$(mktemp)"
trap 'rm -f "$rendered"' EXIT
python3 /dev/stdin "$SCRIPT_DIR/50-nightforge.rules.template" "$rendered" "$HOME_DIR" <<'PYEOF'
import sys
source, target, home = sys.argv[1:4]
with open(source, encoding="utf-8") as handle:
    contents = handle.read()
contents = contents.replace("{{HOME}}", home)
with open(target, "w", encoding="utf-8") as handle:
    handle.write(contents)
PYEOF

install -m 640 "$rendered" /etc/audit/rules.d/50-nightforge.rules
echo "Installed /etc/audit/rules.d/50-nightforge.rules for $HOME_DIR"
