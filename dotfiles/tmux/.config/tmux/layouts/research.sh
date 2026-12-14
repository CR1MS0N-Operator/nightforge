#!/bin/bash
# Research layout — vulnerability research and analysis
SESSION_ID=$(tmux display-message -p '#{session_id}')

tmux new-window -t "$SESSION_ID" -n "research"
tmux split-window -h -t "${SESSION_ID}:research" -p 40
tmux split-window -v -t "${SESSION_ID}:research.0" -p 40
tmux split-window -v -t "${SESSION_ID}:research.1" -p 40
tmux select-pane -t "${SESSION_ID}:research.0"
