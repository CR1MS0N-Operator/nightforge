#!/usr/bin/env bash
# Initialize a new engagement and mark it as the current operator engagement.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <engagement-name> [target]" >&2
  exit 1
fi

NAME="$1"
"$SCRIPT_DIR/create-engagement.sh" "$@"

ENGAGE_ROOT="${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}"
mkdir -p "$ENGAGE_ROOT"
ln -sfn "$ENGAGE_ROOT/$NAME" "$ENGAGE_ROOT/current"

echo "Current engagement: $ENGAGE_ROOT/current -> $ENGAGE_ROOT/$NAME"
echo "Next: $REPO_ROOT/scripts/tmux-engage.sh $NAME"
