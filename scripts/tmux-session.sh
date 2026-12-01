#!/usr/bin/env bash
# Unified launcher for NightForge tmux sessions.
# Usage: tmux-session.sh [base|<engagement-name>]
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENGAGE_ROOT="$(realpath -m "${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}")"

choose_session() {
  local options=("base")
  local dir name

  shopt -s nullglob
  for dir in "$ENGAGE_ROOT"/*/; do
    name="$(basename "$dir")"
    [[ "$name" == "current" ]] && continue
    if [[ "$name" == "archive" || "$name" == "templates" ]] && [[ ! -f "$dir/.engagement" ]]; then
      continue
    fi
    options+=("$name")
  done
  shopt -u nullglob

  if [[ ! -t 0 ]] || ! command -v fzf >/dev/null 2>&1; then
    echo "Available tmux sessions:" >&2
    printf '  %s\n' "${options[@]}" >&2
    return 1
  fi

  printf '%s\n' "${options[@]}" | fzf --prompt="tmux session: " --height=10 --reverse
}

SESSION="${1:-}"
if [[ -z "$SESSION" ]]; then
  SESSION="$(choose_session)" || exit 1
fi

case "$SESSION" in
  base|ops)
    exec "$SCRIPT_DIR/tmux-layout.sh"
    ;;
  *)
    exec "$SCRIPT_DIR/tmux-engage.sh" "$SESSION"
    ;;
esac
