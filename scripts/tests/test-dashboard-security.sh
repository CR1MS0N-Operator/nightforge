#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
python3 /dev/stdin "$ROOT" <<'PY'
import re
import sys
from pathlib import Path

root = Path(sys.argv[1])
html = (root / "web/index.html").read_text()
js = (root / "web/js/dashboard.js").read_text()

def fail(message):
    print(f"dashboard security regression: {message}", file=sys.stderr)
    sys.exit(1)

if 'http-equiv="Content-Security-Policy"' not in html:
    fail('CSP meta policy is missing')
if "script-src 'self' https://cdn.jsdelivr.net" not in html or "unsafe-inline" in re.search(r'script-src ([^;]+)', html).group(1):
    fail('CSP does not restrict scripts to self/jsdelivr without inline script')
for tag in re.findall(r'<(?:script|link)\b[^>]*cdn\.jsdelivr\.net[^>]*>', html):
    if 'integrity="sha384-' not in tag or 'crossorigin="anonymous"' not in tag:
        fail('CDN tag lacks sha384 SRI and anonymous CORS: ' + tag[:120])
if re.search(r'<script(?![^>]*\bsrc=)[^>]*>', html, re.I):
    fail('inline script block present')
if 'onclick=' in js or 'javascript:' in js:
    fail('inline event handler or javascript URL present in dashboard JS')
for escaped in ['&amp;', '&lt;', '&gt;', '&#39;', '&quot;', '&#x60;']:
    if escaped not in js:
        fail('HTML escaping helper is incomplete')
if 'function asNumber' not in js:
    fail('numeric coercion helper missing')
if 'loadLayerDetail("l4")' not in js:
    fail('initially selected layer detail tab is never loaded')
if 'labels: providers.map(esc)' in js:
    fail('canvas chart labels are HTML-escaped and render entities literally')
if 'const byProvider = {};' in js:
    fail('provider aggregation uses a prototype-bearing plain object')
if 'let cls = "badge-ok"' in js:
    fail('unknown task status defaults to the success badge')

print('dashboard security regression tests passed')
PY
