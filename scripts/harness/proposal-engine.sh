#!/usr/bin/env bash
set -euo pipefail
umask 077

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export NIGHTFORGE_HARNESS_PY_LIB="$REPO_ROOT/scripts/harness"

# L5 Proposal Engine — reads failure data, generates improvement proposals.
# Run: scripts/harness/proposal-engine.sh
# Output: data/proposals/proposals.json

FAILURES="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/failures/failures.json"
OUT_DIR="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/proposals"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

mkdir -p -- "$OUT_DIR"
chmod 700 "$OUT_DIR"

if [ ! -f "$FAILURES" ]; then
  python3 /dev/stdin "$OUT_DIR/proposals.json" "$NOW" <<'PYEOF'
import sys, os
sys.path.insert(0, os.environ["NIGHTFORGE_HARNESS_PY_LIB"])
from json_atomic import write_json_atomic
write_json_atomic(sys.argv[1], {'proposals': [], 'total_proposals': 0, 'last_updated': sys.argv[2]})
PYEOF
  exit 0
fi

python3 /dev/stdin "$FAILURES" "$OUT_DIR" "$NOW" <<'PYEOF'
import json, sys, os
sys.path.insert(0, os.environ["NIGHTFORGE_HARNESS_PY_LIB"])
from json_atomic import write_json_atomic

failfile = sys.argv[1]
outdir = sys.argv[2]
now = sys.argv[3]

with open(failfile) as f:
    data = json.load(f)

categories = {c['id']: c for c in data.get('categories', [])}
total_failures = data.get('total_failures', 0)

# Generate proposals based on failure categories
proposals = []

if 'tool_error' in categories and categories['tool_error']['count'] > 5:
    proposals.append({
        'id': 'P1',
        'title': 'Reduce Tool Execution Errors',
        'description': f"Tool execution errors account for {categories['tool_error']['count']} failures. "
                       'Consider adding retry logic, timeout handling, and better error reporting.',
        'category': 'reliability',
        'impact': 'high',
        'effort': 'medium',
        'status': 'pending',
        'failure_source': 'tool_error'
    })

if 'api_error' in categories and categories['api_error']['count'] > 0:
    proposals.append({
        'id': 'P2',
        'title': 'API Provider Error Handling',
        'description': f"API/provider errors account for {categories['api_error']['count']} failures. "
                       'Consider provider fallback and automatic retry on rate limits.',
        'category': 'reliability',
        'impact': 'high',
        'effort': 'medium',
        'status': 'pending',
        'failure_source': 'api_error'
    })

if 'timeout' in categories and categories['timeout']['count'] > 0:
    proposals.append({
        'id': 'P3',
        'title': 'Increase Timeout Thresholds',
        'description': f"Timeouts account for {categories['timeout']['count']} failures. "
                       'Consider increasing default timeouts for long-running operations.',
        'category': 'performance',
        'impact': 'medium',
        'effort': 'low',
        'status': 'pending',
        'failure_source': 'timeout'
    })

if 'stop_reason_error' in categories and categories['stop_reason_error']['count'] > 3:
    proposals.append({
        'id': 'P4',
        'title': 'Session Recovery on Error',
        'description': f"{categories['stop_reason_error']['count']} sessions terminated by error. "
                       'Implement session checkpoint and recovery mechanism.',
        'category': 'reliability',
        'impact': 'high',
        'effort': 'high',
        'status': 'pending',
        'failure_source': 'stop_reason_error'
    })

if total_failures > 50:
    proposals.append({
        'id': 'P5',
        'title': 'Proactive Failure Monitoring',
        'description': f"Total failures ({total_failures}) exceed threshold. "
                       'Set up alerting when failure rate exceeds 10% of sessions.',
        'category': 'monitoring',
        'impact': 'medium',
        'effort': 'low',
        'status': 'pending',
        'failure_source': 'all'
    })

output = {
    'proposals': proposals,
    'total_proposals': len(proposals),
    'last_updated': now
}

write_json_atomic(os.path.join(outdir, 'proposals.json'), output)

print(f'Generated {len(proposals)} proposals from {total_failures} failures')
PYEOF
