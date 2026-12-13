#!/bin/bash
# Engagement layout — active red team work
SESSION_ID=$(tmux display-message -p '#{session_id}')

tmux new-window -t "$SESSION_ID" -n "engagement"
tmux split-window -h -t "${SESSION_ID}:engagement" -p 40
tmux split-window -v -t "${SESSION_ID}:engagement.0" -p 35
tmux split-window -v -t "${SESSION_ID}:engagement.1" -p 40
tmux select-pane -t "${SESSION_ID}:engagement.0"
