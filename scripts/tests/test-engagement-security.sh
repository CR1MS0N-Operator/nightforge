#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
fail() { echo "engagement security regression: $*" >&2; exit 1; }

HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" alpha example.com >/dev/null
for private_dir in "$tmp_dir/engage/alpha" "$tmp_dir/loot/alpha" "$tmp_dir/notes/alpha" "$tmp_dir/exploitdev/alpha"; do
    [[ $(stat -c %a "$private_dir") == 700 ]] || fail "engagement directory is not owner-only: $private_dir"
done
[[ $(stat -c %a "$tmp_dir/engage/alpha/.engagement") == 600 ]] || fail 'engagement metadata is not owner-only'
[[ $(stat -c %a "$tmp_dir/engage/alpha/mitre.log") == 600 ]] || fail 'mitre log is not owner-only'

if HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" "alpha/../bad" >/dev/null 2>&1; then
    fail 'path-like engagement name accepted'
fi
if HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" beta $'bad\033target' >/dev/null 2>&1; then
    fail 'control-character target accepted'
fi

mkdir -p "$tmp_dir/engage/syml" "$tmp_dir/loot/syml" "$tmp_dir/notes/syml" "$tmp_dir/exploitdev/syml"
printf 'sensitive\n' > "$tmp_dir/outside"
ln -s "$tmp_dir/outside" "$tmp_dir/engage/syml/.target"
if HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" syml evil --force >/dev/null 2>&1; then
    fail 'symlinked engagement metadata accepted'
fi
[[ "$(cat "$tmp_dir/outside")" == sensitive ]] || fail 'symlinked metadata target was overwritten'


mkdir -p "$tmp_dir/engage/legacy" "$tmp_dir/loot/legacy" "$tmp_dir/notes/legacy" "$tmp_dir/exploitdev/legacy"
chmod 755 "$tmp_dir/engage/legacy" "$tmp_dir/loot/legacy" "$tmp_dir/notes/legacy" "$tmp_dir/exploitdev/legacy"
HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" legacy example.com --force >/dev/null
for private_dir in "$tmp_dir/engage/legacy" "$tmp_dir/loot/legacy" "$tmp_dir/notes/legacy" "$tmp_dir/exploitdev/legacy"; do
    [[ $(stat -c %a "$private_dir") == 700 ]] || fail "pre-existing engagement directory mode not corrected: $private_dir"
done


# Metadata must remain safely sourceable even when the target contains shell
# substitution syntax, and legacy metadata files must be tightened on reruns.
victim="$tmp_dir/metadata-injection-proof"
injection='$(touch '"$victim"')'
HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" inject "$injection" >/dev/null
[[ ! -e "$victim" ]] || fail 'target executed while writing engagement metadata'
(
    # shellcheck disable=SC1091
    . "$tmp_dir/engage/inject/.engagement"
    [[ "$TARGET" == "$injection" ]]
) || fail 'shell-quoted metadata does not round-trip target'
[[ ! -e "$victim" ]] || fail 'sourcing engagement metadata executed target substitution'

printf 'legacy
' > "$tmp_dir/engage/legacy/.target"
printf 'legacy
' > "$tmp_dir/engage/legacy/mitre.log"
chmod 644 "$tmp_dir/engage/legacy/.target" "$tmp_dir/engage/legacy/mitre.log"
HOME="$tmp_dir" bash "$ROOT/scripts/engagement/create-engagement.sh" legacy example.com >/dev/null
for metadata in "$tmp_dir/engage/legacy/.target" "$tmp_dir/engage/legacy/mitre.log"; do
    [[ $(stat -c %a "$metadata") == 600 ]] || fail "legacy metadata mode not corrected: $metadata"
done


if HOME="$tmp_dir" bash "$ROOT/modules/container/scripts/toolbox-engage.sh" .. --help >/dev/null 2>&1; then
    fail 'toolbox engagement accepts parent-directory traversal name'
fi
if HOME="$tmp_dir" bash "$ROOT/modules/container/scripts/toolbox-engage.sh" . --help >/dev/null 2>&1; then
    fail 'toolbox engagement accepts current-directory traversal name'
fi
[[ ! -e "$tmp_dir/engage/.." ]] || true

echo "engagement security regression tests passed"
