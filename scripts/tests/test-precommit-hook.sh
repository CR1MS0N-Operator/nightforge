#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
fail() { echo "pre-commit hook regression: $*" >&2; exit 1; }

mkdir "$tmp_dir/repo"
cd "$tmp_dir/repo"
git init -q
mkdir -p .beads/hooks
cp "$ROOT/.beads/hooks/pre-commit" .beads/hooks/pre-commit
chmod +x .beads/hooks/pre-commit

printf 'benign\n' > benign.txt
git add benign.txt
if ! .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'benign staged content rejected'
fi

printf '%s\n' 'forever''lx' > bad.txt
git add bad.txt
if .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'operator-name staged content accepted'
fi
git reset -q bad.txt
rm bad.txt

printf 'x\n' > 'space name.txt'
git add 'space name.txt'
if ! .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'filename containing whitespace rejected'
fi

printf 'x\n' > ':colon-name.txt'
git add -- './:colon-name.txt'
if ! .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'filename with a leading colon rejected'
fi
git reset -q -- './:colon-name.txt'
rm -- ':colon-name.txt'

printf 'x\0%s\n' 'forever''lx' > binaryish.bin
git add binaryish.bin
if .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'operator-name content after a NUL byte accepted'
fi
git reset -q binaryish.bin
rm binaryish.bin

escape_name=$'evil\033[2J.txt'
printf '%s\n' 'forever''lx' > "$escape_name"
git add -- "$escape_name"
hook_output="$(.beads/hooks/pre-commit 2>&1 || true)"
if [[ "$hook_output" == *$'\033'* ]]; then
    fail 'hook prints staged filenames without escaping terminal control characters'
fi
git reset -q -- "$escape_name"
rm -- "$escape_name"

printf '%s\n' "10.0."0.23 > ip.txt
git add ip.txt
printf 'safe\n' > ip.txt
if .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'hook trusted cleaned worktree content instead of the staged malicious blob'
fi
git reset -q ip.txt
rm ip.txt

sum_hash="$(printf 'a%.0s' {1..43})="
printf 'example.com/mod v1.0.0 h1:%s\n' "$sum_hash" > go.sum
git add go.sum
if ! .beads/hooks/pre-commit >/dev/null 2>&1; then
    fail 'generated Go module checksum mistaken for a WireGuard key'
fi
git reset -q go.sum
rm go.sum

if ! grep -F 'git -C "$REPO_ROOT" config core.hooksPath .beads/hooks' "$ROOT/install.sh" >/dev/null; then
    fail 'install.sh does not activate repository hooks for fresh checkouts'
fi

echo "pre-commit hook regression tests passed"
