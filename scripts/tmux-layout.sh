#!/usr/bin/env bash
# Create or attach the base NightForge operator tmux session.
set -euo pipefail

SESSION="${NIGHTFORGE_TMUX_SESSION:-${OFFSEC_TMUX_SESSION:-ops}}"
ENGAGE_ROOT="${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}"
LOOT_ROOT="${NIGHTFORGE_LOOT_ROOT:-$HOME/loot}"
NOTES_ROOT="${NIGHTFORGE_NOTES_ROOT:-$HOME/notes}"
EXPLOITDEV_ROOT="${NIGHTFORGE_EXPLOITDEV_ROOT:-$HOME/exploitdev}"

if ! command -v tmux >/dev/null 2>&1; then
  echo "tmux is not installed. Install the workstation profile first." >&2
  exit 1
fi

mkdir -p "$ENGAGE_ROOT" "$LOOT_ROOT" "$NOTES_ROOT" "$EXPLOITDEV_ROOT"
chmod 700 "$LOOT_ROOT" 2>/dev/null || true

if tmux has-session -t "$SESSION" 2>/dev/null; then
  if [[ -t 1 ]]; then
    exec tmux attach -t "$SESSION"
  fi
  echo "tmux session already exists: $SESSION"
  exit 0
fi

tmux new-session -d -s "$SESSION" -n engage -c "$ENGAGE_ROOT"
tmux new-window -t "$SESSION" -n loot -c "$LOOT_ROOT"
tmux new-window -t "$SESSION" -n notes -c "$NOTES_ROOT"
tmux new-window -t "$SESSION" -n exploitdev -c "$EXPLOITDEV_ROOT"
tmux select-window -t "${SESSION}:engage"

if [[ -t 1 ]]; then
  exec tmux attach -t "$SESSION"
fi

echo "Created tmux session: $SESSION"
