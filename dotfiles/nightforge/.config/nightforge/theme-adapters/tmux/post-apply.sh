#!/bin/bash
# Reload generated Omarchy theme snippet into any running tmux server and sync env.
set -euo pipefail

dest="${THEME_ADAPTER_DEST:-${XDG_CONFIG_HOME:-$HOME/.config}/tmux/omarchy-theme.conf}"

if command -v omarchy-theme-set-tmux >/dev/null 2>&1; then
  omarchy-theme-set-tmux >/dev/null 2>&1 || true
fi

if command -v tmux >/dev/null 2>&1 && [[ -f "$dest" ]]; then
  tmux source-file "$dest" >/dev/null 2>&1 || true
fi
