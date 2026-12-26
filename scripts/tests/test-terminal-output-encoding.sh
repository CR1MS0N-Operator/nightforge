#!/usr/bin/env bash
set -euo pipefail

TEST_ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
MODULES="$TEST_ROOT/dotfiles/operator-terminal/.config/operator-terminal/modules"

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

fail() {
    echo "terminal-output regression: $*" >&2
    exit 1
}

assert_literal_escape_kept() {
    local output="$1" needle="$2"
    [[ "$output" != *$'\033[2J'* ]] || fail "escape sequence was interpreted"
    [[ "$output" == *"$needle"* ]] || fail "literal backslash sequence missing from output: $(printf '%q' "$output")"
}

assert_exact_output() {
    local output="$1" expected="$2"
    [[ "$output" == "$expected" ]] || fail "unexpected sanitized output: got $(printf '%q' "$output"), want $(printf '%q' "$expected")"
}

# A literal backslash sequence is text, not terminal control, and must stay text.
repo="$tmp_dir/evil\\033[2Jrepo"
mkdir -p "$repo"
git -C "$repo" init -q
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config user.name test
git -C "$repo" commit --allow-empty -qm init

output="$(cd "$repo" && bash "$MODULES/git-context.sh")"
assert_literal_escape_kept "$output" 'evil\033[2Jrepo'

home_dir="$tmp_dir/home"
mkdir -p "$home_dir/engage/active"
printf 'target\\033[2Jerase\n' > "$home_dir/engage/active/.target"
ln -s active "$home_dir/engage/current"
output="$(HOME="$home_dir" bash "$MODULES/target-tracking.sh")"
assert_literal_escape_kept "$output" 'target\033[2Jerase'

rm -f "$home_dir/engage/active/.target"
printf 'NAME=active\nTARGET=meta\\033[2Jerase\n' > "$home_dir/engage/active/.engagement"
output="$(cd "$home_dir/engage/active" && HOME="$home_dir" bash "$MODULES/engagement-context.sh")"
assert_literal_escape_kept "$output" 'meta\033[2Jerase'

# Real control bytes in hostile filenames/metadata must never be emitted:
# printf '%s' is not enough because the terminal itself interprets them.
repo_control="$tmp_dir/evil"$'\033'"[2Jrepo"
mkdir -p "$repo_control"
git -C "$repo_control" init -q -b master
git -C "$repo_control" config user.email test@example.invalid
git -C "$repo_control" config user.name test
git -C "$repo_control" commit --allow-empty -qm init
output="$(cd "$repo_control" && bash "$MODULES/git-context.sh")"
assert_exact_output "$output" $'\033[0;32m[✓] Git:\033[0m evil[2Jrepo (master) - clean'

printf 'target\033[2Jerase\n' > "$home_dir/engage/active/.target"
output="$(HOME="$home_dir" bash "$MODULES/target-tracking.sh")"
assert_exact_output "$output" $'\033[0;31m[🎯] Target:\033[0m target[2Jerase'

rm -f "$home_dir/engage/active/.target"
printf 'NAME=active\nTARGET=meta\033[2Jerase\n' > "$home_dir/engage/active/.engagement"
output="$(cd "$home_dir/engage/active" && HOME="$home_dir" bash "$MODULES/engagement-context.sh")"
assert_exact_output "$output" $'\033[1;33m[⚡] ENGAGEMENT:\033[0m active (active)\n\033[0;36m[→] Target:\033[0m meta[2Jerase'

# Unicode bidi/zero-width controls are display injection too, even though they
# are not ASCII control bytes.
printf 'target\u202e2Jerase\u2066
' > "$home_dir/engage/active/.target"
output="$(HOME="$home_dir" bash "$MODULES/target-tracking.sh")"
assert_exact_output "$output" $'\033[0;31m[🎯] Target:\033[0m target2Jerase'

echo "terminal output encoding regression tests passed"
