#!/bin/bash
# Reload generated Omarchy theme snippet into any running tmux server and sync env.
set -euo pipefail

dest="${THEME_ADAPTER_DEST:-${XDG_CONFIG_HOME:-$HOME/.config}/tmux/omarchy-theme.conf}"

command -v tmux >/dev/null 2>&1 || exit 0
tmux show-options -g >/dev/null 2>&1 || exit 0

if [[ -z "${THEME_ADAPTER_COLORS_FILE:-}" ]] && command -v omarchy-theme-set-tmux >/dev/null 2>&1; then
  omarchy-theme-set-tmux >/dev/null 2>&1 || true
fi

if [[ -f "$dest" ]]; then
  tmux source-file "$dest"
fi
