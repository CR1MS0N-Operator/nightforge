#!/usr/bin/env bash
# Initialize a new engagement and mark it as the current operator engagement.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

usage() {
  echo "Usage: $0 <engagement-name> [target] [--force]" >&2
}

POSITIONAL=()
for arg in "$@"; do
  case "$arg" in
    --force) ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "Unknown option: $arg" >&2; usage; exit 1 ;;
    *) POSITIONAL+=("$arg") ;;
  esac
done

if [[ ${#POSITIONAL[@]} -lt 1 || ${#POSITIONAL[@]} -gt 2 ]]; then
  usage
  exit 1
fi

NAME="${POSITIONAL[0]}"
if [[ "$NAME" == "current" || "$NAME" == "base" || "$NAME" == "ops" || ! "$NAME" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "Invalid or reserved engagement name: $NAME" >&2
  exit 1
fi

ENGAGE_ROOT="$(realpath -m "${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}")"
mkdir -p "$ENGAGE_ROOT"
if [[ -e "$ENGAGE_ROOT/current" && ! -L "$ENGAGE_ROOT/current" && ! -d "$ENGAGE_ROOT/current" ]]; then
  echo "Cannot activate engagement: $ENGAGE_ROOT/current exists and is not a symlink" >&2
  exit 1
fi

"$SCRIPT_DIR/create-engagement.sh" "$@"

if [[ -e "$ENGAGE_ROOT/current" && ! -L "$ENGAGE_ROOT/current" ]]; then
  ARCHIVE_ROOT="$ENGAGE_ROOT/.archive"
  ARCHIVE_DIR="$ARCHIVE_ROOT/current-$(date +%Y%m%d-%H%M%S)-$$"
  mkdir -p "$ARCHIVE_ROOT"
  chmod 700 "$ARCHIVE_ROOT" 2>/dev/null || true
  mv "$ENGAGE_ROOT/current" "$ARCHIVE_DIR"
  echo "Migrated legacy current directory to: $ARCHIVE_DIR" >&2
fi

ln -sfn "$ENGAGE_ROOT/$NAME" "$ENGAGE_ROOT/current"

echo "Current engagement: $ENGAGE_ROOT/current -> $ENGAGE_ROOT/$NAME"
printf 'Next: %q %q\n' "$REPO_ROOT/scripts/tmux-engage.sh" "$NAME"
