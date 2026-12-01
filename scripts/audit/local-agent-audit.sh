#!/usr/bin/env bash
# Run the standard read-only auditctl pass for the local-agent security audit.
set -euo pipefail

out_dir="${SECURITY_AUDIT_OUT:-$HOME/security-audit/runs}"
repos_under="${SECURITY_AUDIT_REPOS_UNDER:-$HOME/Projects}"
fail_on="${SECURITY_AUDIT_FAIL_ON:-none}"

if [[ "$(id -u)" -eq 0 ]]; then
    echo "local-agent-audit: run as the operator's user, not root" >&2
    exit 2
fi
if ! command -v auditctl >/dev/null 2>&1; then
    echo "local-agent-audit: auditctl not found; build or install cmd/auditctl first" >&2
    exit 2
fi

mkdir -p "$out_dir"
chmod 700 "$out_dir"

args=(--out "$out_dir" --fail-on "$fail_on")
if [[ -d "$repos_under" ]]; then
    args+=(--repos-under "$repos_under")
else
    echo "local-agent-audit: $repos_under not found; running a host-only audit" >&2
fi
if [[ -f "$out_dir/latest.json" ]]; then
    args+=(--baseline "$out_dir/latest.json")
else
    echo "local-agent-audit: no previous latest.json; this is the baseline run" >&2
fi

auditctl "${args[@]}"

echo "local-agent-audit: report $out_dir/latest.md"
echo "local-agent-audit: evidence $out_dir/latest.json"
echo "local-agent-audit: hand the Needs root section to the operator; do not run it"
