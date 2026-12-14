#!/usr/bin/env bash
set -euo pipefail
umask 077

usage() {
  cat <<'USAGE'
Usage:
  toolbox-engage.sh <engagement-name> [--runtime podman|docker] [--image IMAGE]

Defaults:
  --runtime podman
  --image   localhost/offsec-toolbox:0.1.0

Mounts (explicit):
  ~/engage/<name>      -> /work/engage
  ~/loot/<name>        -> /work/loot
  ~/notes/<name>       -> /work/notes
  ~/exploitdev/<name>  -> /work/exploitdev

USAGE
}

[[ $# -ge 1 ]] || { usage; exit 1; }
NAME="$1"; shift

if [[ "$NAME" == "current" || "$NAME" == "base" || "$NAME" == "ops" || ! "$NAME" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "Invalid engagement name: $NAME" >&2
  exit 2
fi

RUNTIME="podman"
IMAGE="localhost/offsec-toolbox:0.1.0"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --runtime|--image)
      if [[ $# -lt 2 ]]; then
        echo "Missing value for $1" >&2
        exit 2
      fi
      ;;
  esac
  case "$1" in
    --runtime) RUNTIME="$2"; shift 2 ;;
    --image) IMAGE="$2"; shift 2 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown arg: $1"; usage; exit 1 ;;
  esac
done

case "$RUNTIME" in
  podman|docker) ;;
  *) echo "Invalid runtime: $RUNTIME (use podman or docker)" >&2; exit 2 ;;
esac

E="$HOME/engage/$NAME"
L="$HOME/loot/$NAME"
N="$HOME/notes/$NAME"
X="$HOME/exploitdev/$NAME"

mkdir -p -- "$E" "$L" "$N" "$X"
chmod 700 "$E" "$L" "$N" "$X"

run_args=("$RUNTIME" run --rm -it
  --network=bridge
  --security-opt=no-new-privileges
  --cap-drop=ALL
  -e TERM="${TERM:-xterm-256color}"
)
if [[ "$RUNTIME" == "podman" ]]; then
  run_args+=(--userns=keep-id)
fi
run_args+=(
  -v "$E:/work/engage:Z"
  -v "$L:/work/loot:Z"
  -v "$N:/work/notes:Z"
  -v "$X:/work/exploitdev:Z"
  -w /work/engage
  "$IMAGE"
)

exec "${run_args[@]}"

