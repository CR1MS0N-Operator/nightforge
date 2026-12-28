#!/bin/bash
# Build and install the Infinitary theme-sync helper used by the theme-set.d hook.
# Usage: scripts/install-infinitary-theme-sync.sh [destination]

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TARGET="${1:-$HOME/.local/bin/infinitary-theme-sync}"

mkdir -p "$(dirname "$TARGET")"
STAGING="$(mktemp "$TARGET.tmp.XXXXXX")"
trap 'rm -f "$STAGING"' EXIT

(cd "$REPO_ROOT" && go build -o "$STAGING" ./cmd/infinitary-theme-sync/)
chmod 755 "$STAGING"
mv -f "$STAGING" "$TARGET"
trap - EXIT
echo "[+] Installed $TARGET"
