#!/bin/bash
# Passthrough to the unified tmux session launcher in the nightforge repo.
NIGHTFORGE_ROOT="${NIGHTFORGE_ROOT:-$HOME/.local/share/nightforge}"
exec "$NIGHTFORGE_ROOT/scripts/tmux-session.sh" "$@"
