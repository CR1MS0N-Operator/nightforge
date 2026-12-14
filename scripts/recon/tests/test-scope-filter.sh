#!/usr/bin/env bash
set -euo pipefail

TEST_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
RECON_DIR="$(cd -- "$TEST_DIR/.." && pwd)"
# shellcheck source=../scope-filter-lib.sh
source "$RECON_DIR/scope-filter-lib.sh"

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

cat > "$tmp_dir/scope.txt" <<'SCOPE'
example.com
*.example.com
192.0.2.8/30
!bad.example.com
SCOPE
cat > "$tmp_dir/exclude.txt" <<'EXCLUDE'
excluded.example.com
198.51.100.0/24
EXCLUDE
cat > "$tmp_dir/input.txt" <<'INPUT'
example.com
api.example.com
deep.api.example.com
bad.example.com
excluded.example.com
other.com
192.0.2.8
192.0.2.9
192.0.2.10
192.0.2.11
192.0.2.12
198.51.100.10
INPUT

scope_filter_file "$tmp_dir/scope.txt" "$tmp_dir/exclude.txt" "$tmp_dir/input.txt" "$tmp_dir/output.txt"
cat > "$tmp_dir/expected.txt" <<'EXPECTED'
example.com
api.example.com
deep.api.example.com
192.0.2.8
192.0.2.9
192.0.2.10
192.0.2.11
EXPECTED

if ! cmp -s "$tmp_dir/expected.txt" "$tmp_dir/output.txt"; then
    echo "scope output mismatch" >&2
    diff -u "$tmp_dir/expected.txt" "$tmp_dir/output.txt" >&2 || true
    exit 1
fi

if scope_filter_file "$tmp_dir/scope.txt" "$tmp_dir/exclude.txt" "$tmp_dir/input.txt" "$tmp_dir/no-parent/output.txt" 2>/dev/null; then
    echo "scope filter unexpectedly wrote outside an existing output directory" >&2
    exit 1
fi

printf 'bad rule!\n' > "$tmp_dir/bad-scope.txt"
if scope_filter_file "$tmp_dir/bad-scope.txt" "" "$tmp_dir/input.txt" "$tmp_dir/bad-output.txt" 2>/dev/null; then
    echo "scope filter accepted a malformed rule" >&2
    exit 1
fi

if [[ "$(scope_safe_filename 'evil/../../x y')" == *'/'* ]]; then
    echo "scope_safe_filename left a path separator" >&2
    exit 1
fi


cat > "$tmp_dir/resolved.jsonl" <<'RESOLVED'
{"host":"example.com","a":["192.0.2.8"]}
{"host":"other.com","a":["192.0.2.10"]}
{"host":"evil.com","a":["198.51.100.10"]}
{"host":"mixed.com","a":["192.0.2.9","198.51.100.10"]}
{"host":"mixed-unlisted.com","a":["192.0.2.9","203.0.113.10"]}
{"host":"bad.example.com","a":["192.0.2.9"]}
{"host":"v6only.com","aaaa":["2001:db8::1"]}
{"host":"unresolved.example.com"}
RESOLVED
scope_filter_resolved_file "$tmp_dir/scope.txt" "$tmp_dir/exclude.txt"     "$tmp_dir/resolved.jsonl" "$tmp_dir/resolved-hosts.txt" "$tmp_dir/resolved.txt"
cat > "$tmp_dir/expected-resolved-hosts.txt" <<'EXPECTED'
example.com
other.com
EXPECTED
if ! cmp -s "$tmp_dir/expected-resolved-hosts.txt" "$tmp_dir/resolved-hosts.txt"; then
    echo "resolved scope host output mismatch" >&2
    diff -u "$tmp_dir/expected-resolved-hosts.txt" "$tmp_dir/resolved-hosts.txt" >&2 || true
    exit 1
fi
if grep -q 'mixed.com\|mixed-unlisted.com\|evil.com\|bad.example.com\|v6only.com' "$tmp_dir/resolved.txt"; then
    echo "resolved text output contains an out-of-scope host" >&2
    cat "$tmp_dir/resolved.txt" >&2
    exit 1
fi

printf '{not json}
' > "$tmp_dir/bad-resolved.jsonl"
printf 'sensitive
' > "$tmp_dir/victim.txt"
ln -s "$tmp_dir/victim.txt" "$tmp_dir/bad-live-hosts.txt"
if scope_filter_resolved_file "" "" "$tmp_dir/bad-resolved.jsonl"     "$tmp_dir/bad-live-hosts.txt" "$tmp_dir/bad-resolved.txt" 2>/dev/null; then
    echo "resolved scope filter accepted malformed dnsx JSON" >&2
    exit 1
fi
if [[ "$(cat "$tmp_dir/victim.txt")" != sensitive ]]; then
    echo "resolved scope filter followed a pre-placed output symlink" >&2
    exit 1
fi


printf 'evil\x1b[2k.example.com\n' > "$tmp_dir/control-host.txt"
: > "$tmp_dir/no-positive-scope.txt"
scope_filter_file "$tmp_dir/no-positive-scope.txt" "" "$tmp_dir/control-host.txt" "$tmp_dir/control-output.txt"
if [[ -s "$tmp_dir/control-output.txt" ]]; then
    echo "scope filter emitted a control-character hostname" >&2
    exit 1
fi
printf '%s\n' '{"host":"evil\u001b[2k.example.com","a":["192.0.2.8"]}' > "$tmp_dir/control-resolved.jsonl"
scope_filter_resolved_file "$tmp_dir/no-positive-scope.txt" "" "$tmp_dir/control-resolved.jsonl"     "$tmp_dir/control-resolved-hosts.txt" "$tmp_dir/control-resolved.txt"
if [[ -s "$tmp_dir/control-resolved-hosts.txt" ]]; then
    echo "resolved scope filter emitted a control-character hostname" >&2
    exit 1
fi

echo "scope filter regression tests passed"
