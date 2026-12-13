#!/usr/bin/env bash
set -euo pipefail
umask 077

SESSION="${NIGHTOWL_TMUX_SESSION:-nightowl}"

if [[ ! "$SESSION" =~ ^[A-Za-z0-9_-]+$ ]]; then
  echo "Invalid tmux session name: $SESSION" >&2
  exit 2
fi

CODE_DIR="${NIGHTOWL_CODE_DIR:-$HOME/projects/nightowl}"
RUNS_DIR="${NIGHTOWL_RUNS_DIR:-$HOME/engage/nightowl/runs}"
NOTES_DIR="${NIGHTOWL_NOTES_DIR:-$HOME/notes}"
EXPLOIT_DIR="${OFFSEC_EXPLOITDEV_DIR:-$HOME/exploitdev}"

mkdir -p "$RUNS_DIR"
chmod 700 "$RUNS_DIR"

if tmux has-session -t "$SESSION" 2>/dev/null; then
  exec tmux attach -t "$SESSION"
fi

# code window (2 panes). tmux -c passes the working directory directly;
# do not send cd commands as keystrokes where shell expansion can reparse them.
tmux new-session -d -s "$SESSION" -n code -c "$CODE_DIR"
tmux split-window -h -t "${SESSION}:code" -c "$CODE_DIR"

# runs window
tmux new-window -t "$SESSION" -n runs -c "$RUNS_DIR"

# notes window
tmux new-window -t "$SESSION" -n notes -c "$NOTES_DIR"

# exploitdev window
tmux new-window -t "$SESSION" -n exploitdev -c "$EXPLOIT_DIR"

tmux select-window -t "${SESSION}:code"
exec tmux attach -t "$SESSION"
