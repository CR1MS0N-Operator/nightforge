#!/bin/bash
# Daily operator layout — NightForge work session
SESSION_ID=$(tmux display-message -p '#{session_id}')

tmux new-window -t "$SESSION_ID" -n "daily"
tmux split-window -h -t "${SESSION_ID}:daily" -p 35
tmux split-window -v -t "${SESSION_ID}:daily.1" -p 40
tmux select-pane -t "${SESSION_ID}:daily.0"
