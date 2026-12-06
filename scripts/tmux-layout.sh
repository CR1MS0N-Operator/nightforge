#!/usr/bin/env bash
# Create or attach the base NightForge operator tmux session.
set -euo pipefail

SESSION="${NIGHTFORGE_TMUX_SESSION:-${OFFSEC_TMUX_SESSION:-ops}}"
SESSION="${SESSION//./%2E}"
SESSION_TARGET="=$SESSION"
ENGAGE_ROOT="$(realpath -m "${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}")"
LOOT_ROOT="$(realpath -m "${NIGHTFORGE_LOOT_ROOT:-$HOME/loot}")"
NOTES_ROOT="$(realpath -m "${NIGHTFORGE_NOTES_ROOT:-$HOME/notes}")"
EXPLOITDEV_ROOT="$(realpath -m "${NIGHTFORGE_EXPLOITDEV_ROOT:-$HOME/exploitdev}")"

if ! command -v tmux >/dev/null 2>&1; then
  echo "tmux is not installed. Install the workstation profile first." >&2
  exit 1
fi

mkdir -p "$ENGAGE_ROOT" "$LOOT_ROOT" "$NOTES_ROOT" "$EXPLOITDEV_ROOT"
chmod 700 "$LOOT_ROOT" 2>/dev/null || true

if tmux has-session -t "$SESSION_TARGET" 2>/dev/null; then
  if [[ -t 1 ]]; then
    exec tmux attach -t "$SESSION_TARGET"
  fi
  echo "tmux session already exists: $SESSION"
  exit 0
fi

tmux new-session -d -s "$SESSION" -n engage -c "$ENGAGE_ROOT"
tmux new-window -t "$SESSION_TARGET" -n loot -c "$LOOT_ROOT"
tmux new-window -t "$SESSION_TARGET" -n notes -c "$NOTES_ROOT"
tmux new-window -t "$SESSION_TARGET" -n exploitdev -c "$EXPLOITDEV_ROOT"
tmux select-window -t "${SESSION_TARGET}:engage"

if [[ -t 1 ]]; then
  exec tmux attach -t "$SESSION_TARGET"
fi

echo "Created tmux session: $SESSION"
