#!/usr/bin/env bash
set -euo pipefail

python3 /dev/stdin "${1:-dotfiles/opencode/.config/opencode/opencode.json}" <<'PYEOF'
import json
import re
import sys

path = sys.argv[1]
with open(path, encoding="utf-8") as handle:
    config = json.load(handle)

errors = []
if "plugin" in config:
    errors.append("third-party opencode plugins are disabled until their dependency tree is vulnerability-free")

exact = re.compile(r"^@?[A-Za-z0-9._/-]+@[0-9]+\.[0-9]+\.[0-9]+$")

def check_spec(spec, label):
    if not exact.fullmatch(spec):
        errors.append(f"{label} is not an exact semver pin: {spec}")

for provider, provider_config in config.get("provider", {}).items():
    spec = provider_config.get("npm", "")
    check_spec(spec, f"provider {provider} npm package")

for server, server_config in config.get("mcp", {}).items():
    args = server_config.get("args", [])
    package_args = [arg for arg in args if isinstance(arg, str) and (arg.startswith("@") or "/" in arg)]
    for spec in package_args:
        check_spec(spec, f"MCP server {server} package")

if errors:
    for error in errors:
        print(error, file=sys.stderr)
    sys.exit(1)
print("opencode config security regression tests passed")
PYEOF
