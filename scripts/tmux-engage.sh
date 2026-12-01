#!/usr/bin/env bash
# Create or attach a structured tmux session for one engagement.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <engagement-name>" >&2
  exit 1
fi

NAME="$1"
if [[ ! "$NAME" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "Invalid engagement name: $NAME" >&2
  exit 1
fi

if ! command -v tmux >/dev/null 2>&1; then
  echo "tmux is not installed. Install the workstation profile first." >&2
  exit 1
fi

"$SCRIPT_DIR/engagement/create-engagement.sh" "$NAME"

SESSION="eng-$NAME"
ENGAGE_ROOT="${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}"
LOOT_ROOT="${NIGHTFORGE_LOOT_ROOT:-$HOME/loot}"
NOTES_ROOT="${NIGHTFORGE_NOTES_ROOT:-$HOME/notes}"
EXPLOITDEV_ROOT="${NIGHTFORGE_EXPLOITDEV_ROOT:-$HOME/exploitdev}"

ENGAGE_DIR="$ENGAGE_ROOT/$NAME"
LOOT_DIR="$LOOT_ROOT/$NAME"
NOTES_DIR="$NOTES_ROOT/$NAME"
EXPLOITDEV_DIR="$EXPLOITDEV_ROOT/$NAME"

mkdir -p "$ENGAGE_DIR/recon" "$ENGAGE_DIR/reports" "$LOOT_DIR" "$NOTES_DIR" "$EXPLOITDEV_DIR"
chmod 700 "$LOOT_DIR" 2>/dev/null || true

if tmux has-session -t "$SESSION" 2>/dev/null; then
  if [[ -t 1 ]]; then
    exec tmux attach -t "$SESSION"
  fi
  echo "tmux session already exists: $SESSION"
  exit 0
fi

tmux new-session -d -s "$SESSION" -n recon -c "$ENGAGE_DIR"
tmux split-window -h -p 50 -t "${SESSION}:recon" -c "$ENGAGE_DIR"
tmux new-window -t "$SESSION" -n loot -c "$LOOT_DIR"
tmux new-window -t "$SESSION" -n notes -c "$NOTES_DIR"
tmux new-window -t "$SESSION" -n exploitdev -c "$EXPLOITDEV_DIR"
tmux new-window -t "$SESSION" -n server -c "$ENGAGE_DIR"
tmux select-window -t "${SESSION}:recon"

if [[ -t 1 ]]; then
  exec tmux attach -t "$SESSION"
fi

echo "Created tmux session: $SESSION"
