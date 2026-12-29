#!/usr/bin/env bash
# Create or attach a structured tmux session for one engagement.
set -euo pipefail
umask 077

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <engagement-name>" >&2
  exit 1
fi

NAME="$1"
if [[ "$NAME" == "current" || ! "$NAME" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "Invalid or reserved engagement name: $NAME" >&2
  exit 1
fi

if ! command -v tmux >/dev/null 2>&1; then
  echo "tmux is not installed. Install the workstation profile first." >&2
  exit 1
fi

"$SCRIPT_DIR/engagement/create-engagement.sh" "$NAME"

# tmux rewrites dots in session names. Percent-encode them instead so
# dotted names work and cannot collide with underscores in other names.
TMUX_NAME="${NAME//./%2E}"
SESSION="eng-$TMUX_NAME"
SESSION_TARGET="=$SESSION"
ENGAGE_ROOT="$(realpath -m "${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}")"
LOOT_ROOT="$(realpath -m "${NIGHTFORGE_LOOT_ROOT:-$HOME/loot}")"
NOTES_ROOT="$(realpath -m "${NIGHTFORGE_NOTES_ROOT:-$HOME/notes}")"
EXPLOITDEV_ROOT="$(realpath -m "${NIGHTFORGE_EXPLOITDEV_ROOT:-$HOME/exploitdev}")"

ENGAGE_DIR="$ENGAGE_ROOT/$NAME"
LOOT_DIR="$LOOT_ROOT/$NAME"
NOTES_DIR="$NOTES_ROOT/$NAME"
EXPLOITDEV_DIR="$EXPLOITDEV_ROOT/$NAME"

mkdir -p "$ENGAGE_DIR/recon" "$ENGAGE_DIR/reports" "$LOOT_DIR" "$NOTES_DIR" "$EXPLOITDEV_DIR"
chmod 700 "$ENGAGE_DIR" "$LOOT_DIR" "$NOTES_DIR" "$EXPLOITDEV_DIR"

if tmux has-session -t "$SESSION_TARGET" 2>/dev/null; then
  if [[ -t 1 ]]; then
    exec tmux attach -t "$SESSION_TARGET"
  fi
  echo "tmux session already exists: $SESSION"
  exit 0
fi

tmux new-session -d -s "$SESSION" -n recon -c "$ENGAGE_DIR"
tmux split-window -h -p 50 -t "${SESSION_TARGET}:recon" -c "$ENGAGE_DIR"
tmux new-window -t "$SESSION_TARGET" -n loot -c "$LOOT_DIR"
tmux new-window -t "$SESSION_TARGET" -n notes -c "$NOTES_DIR"
tmux new-window -t "$SESSION_TARGET" -n exploitdev -c "$EXPLOITDEV_DIR"
tmux new-window -t "$SESSION_TARGET" -n server -c "$ENGAGE_DIR"
tmux select-window -t "${SESSION_TARGET}:recon"

if [[ -t 1 ]]; then
  exec tmux attach -t "$SESSION_TARGET"
fi

echo "Created tmux session: $SESSION"
