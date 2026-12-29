#!/usr/bin/env bash
# Create a NightForge engagement using the standard directory contract.
set -euo pipefail
umask 077

usage() {
  cat <<'USAGE'
Usage: create-engagement.sh <engagement-name> [target] [--force]

Creates the standard per-engagement directories and metadata:
  ~/engage/<name>/       working files, recon output, reports
  ~/loot/<name>/         sensitive artifacts (0700)
  ~/notes/<name>/        notes
  ~/exploitdev/<name>/   exploit development

Compatibility symlinks inside ~/engage/<name>/ point loot/, notes/, and
exploitdev/ at the standard roots so shell aliases keep working.
USAGE
}

FORCE=0
POSITIONAL=()
for arg in "$@"; do
  case "$arg" in
    --force) FORCE=1 ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "Unknown option: $arg"; usage; exit 1 ;;
    *) POSITIONAL+=("$arg") ;;
  esac
done

NAME="${POSITIONAL[0]:-}"
TARGET="${POSITIONAL[1]:-TBD}"
[[ ${#POSITIONAL[@]} -le 2 ]] || { usage; exit 1; }

if [[ -z "$NAME" ]]; then
  usage
  exit 1
fi

if [[ "$NAME" == "current" || "$NAME" == "base" || "$NAME" == "ops" || ! "$NAME" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
  echo "Invalid or reserved engagement name: $NAME" >&2
  exit 1
fi

if [[ "$TARGET" =~ [[:cntrl:]] || "$TARGET" == *\\* ]]; then
  echo "Target must be printable text without control characters or backslashes." >&2
  exit 1
fi

ENGAGE_ROOT="$(realpath -m "${NIGHTFORGE_ENGAGE_ROOT:-$HOME/engage}")"
LOOT_ROOT="$(realpath -m "${NIGHTFORGE_LOOT_ROOT:-$HOME/loot}")"
NOTES_ROOT="$(realpath -m "${NIGHTFORGE_NOTES_ROOT:-$HOME/notes}")"
EXPLOITDEV_ROOT="$(realpath -m "${NIGHTFORGE_EXPLOITDEV_ROOT:-$HOME/exploitdev}")"

ENGAGE_DIR="$ENGAGE_ROOT/$NAME"
LOOT_DIR="$LOOT_ROOT/$NAME"
NOTES_DIR="$NOTES_ROOT/$NAME"
EXPLOITDEV_DIR="$EXPLOITDEV_ROOT/$NAME"

mkdir -p "$ENGAGE_DIR/recon" "$ENGAGE_DIR/reports" "$ENGAGE_DIR/screenshots" \
  "$LOOT_DIR" "$NOTES_DIR" "$EXPLOITDEV_DIR"
chmod 700 "$ENGAGE_ROOT" "$LOOT_ROOT" "$NOTES_ROOT" "$EXPLOITDEV_ROOT" \
  "$ENGAGE_DIR" "$LOOT_DIR" "$NOTES_DIR" "$EXPLOITDEV_DIR"

ensure_symlink() {
  local path="$1" target="$2"
  if [[ -L "$path" ]] || [[ ! -e "$path" ]]; then
    ln -sfn "$target" "$path"
  elif [[ -d "$path" ]]; then
    echo "Keeping existing directory instead of symlink: $path" >&2
  else
    printf 'Cannot create compatibility link: %s already exists\n' "$path" >&2
    return 1
  fi
}

ensure_symlink "$ENGAGE_DIR/loot" "$LOOT_DIR"
ensure_symlink "$ENGAGE_DIR/notes" "$NOTES_DIR"
ensure_symlink "$ENGAGE_DIR/exploitdev" "$EXPLOITDEV_DIR"

write_private_atomic() {
  local path="$1" tmp
  tmp="$(mktemp "$path.XXXXXX")" || return 1
  cat > "$tmp"
  chmod 600 "$tmp"
  mv -f -- "$tmp" "$path"
}

for metadata_file in "$ENGAGE_DIR/.engagement" "$ENGAGE_DIR/.target" "$ENGAGE_DIR/mitre.log" "$NOTES_DIR/README.md"; do
  if [[ -L "$metadata_file" ]]; then
    printf '%s\n' "Refusing to replace symlinked engagement metadata: $metadata_file" >&2
    exit 1
  fi
done

if [[ "$FORCE" -eq 1 || ! -f "$ENGAGE_DIR/.engagement" ]]; then
  # Keep this legacy KEY=value metadata safely sourceable. Targets are freeform
  # operator text, so without shell quoting a value containing $(...) would
  # execute if an operator sourced the file by hand. The canonical raw target
  # remains in .target for scripts.
  TARGET_SHELL="$(printf '%q' "$TARGET")"
  write_private_atomic "$ENGAGE_DIR/.engagement" <<EOF
NAME=$NAME
TARGET=$TARGET_SHELL
CREATED=$(date -Iseconds)
STATUS=active
EOF
fi

if [[ "$FORCE" -eq 1 || ! -f "$ENGAGE_DIR/.target" ]]; then
  printf '%s\n' "$TARGET" | write_private_atomic "$ENGAGE_DIR/.target"
fi

touch "$ENGAGE_DIR/mitre.log"
for metadata_file in "$ENGAGE_DIR/.engagement" "$ENGAGE_DIR/.target" "$ENGAGE_DIR/mitre.log" "$NOTES_DIR/README.md"; do
  [[ ! -f "$metadata_file" ]] || chmod 600 "$metadata_file"
done

if [[ "$FORCE" -eq 1 || ! -f "$NOTES_DIR/README.md" ]]; then
  write_private_atomic "$NOTES_DIR/README.md" <<EOF
# Engagement: $NAME

**Target:** $TARGET
**Created:** $(date '+%Y-%m-%d %H:%M:%S')
**Operator:** $(whoami)

## Objectives

- [ ] Initial reconnaissance
- [ ] Vulnerability identification
- [ ] Exploitation
- [ ] Privilege escalation
- [ ] Lateral movement
- [ ] Data exfiltration
- [ ] Persistence
- [ ] Cleanup

## Timeline

| Date | Phase | Notes |
|------|-------|-------|
| $(date '+%Y-%m-%d') | Recon | Starting reconnaissance |

## Findings

### Critical

### High

### Medium

### Low

## Commands Run

\`\`\`bash
# Add commands here as you work
\`\`\`

## References

- Add references here
EOF
fi

echo "Engagement ready: $ENGAGE_DIR"
echo "  loot:      $LOOT_DIR"
echo "  notes:     $NOTES_DIR"
echo "  exploitdev: $EXPLOITDEV_DIR"
