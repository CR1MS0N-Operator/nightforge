#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
COMPOSE="$ROOT/10-layer-stack/observability-stack/docker-compose.yml"

python3 - "$COMPOSE" "$ROOT" <<'PY'
import re
import sys

text = open(sys.argv[1], encoding="utf-8").read()
images = re.findall(r"^\s+image:\s*(\S+)\s*$", text, re.MULTILINE)
if len(images) != 3:
    raise SystemExit("observability security regression: unexpected image count")
for image in images:
    if not re.search(r":v?[0-9][^@]*@sha256:[0-9a-f]{64}$", image):
        raise SystemExit(f"observability security regression: {image} is not tag-and-digest pinned")
for needle, label in [
    ("127.0.0.2:31745:31745", "prometheus is not published only on loopback"),
    ("127.0.0.1:31746:31746", "grafana is not published only on loopback"),
    ("--web.listen-address=0.0.0.0:31750", "node-exporter does not listen on the private container network"),
    ("GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_ADMIN_PASSWORD:?", "grafana password is not required at render time"),
]:
    if needle not in text:
        raise SystemExit(f"observability security regression: {label}")

if "network_mode: host" in text:
    raise SystemExit("observability security regression: host networking reintroduced")

for doc in [
    "10-layer-stack/README.md",
    "10-layer-stack/observability-stack/TROUBLESHOOTING.md",
    "10-layer-stack/observability-stack/.env.example",
]:
    doc_text = open(sys.argv[2] + "/" + doc, encoding="utf-8").read()
    if "chmod 600 .env" not in doc_text:
        raise SystemExit(f"observability security regression: {doc} does not require owner-only .env permissions")

services = text.split("\nservices:\n", 1)[1].split("\nvolumes:\n", 1)[0]
def service_section(name):
    section = services.split(f"  {name}:\n", 1)[1]
    end = re.search(r"(?m)^  \S", section)
    return section[: end.start()] if end else section

node = service_section("node-exporter")
if "ports:" in node:
    raise SystemExit("observability security regression: node-exporter must not publish a host port")
for service in ("prometheus", "grafana", "node-exporter"):
    if "- observability" not in service_section(service):
        raise SystemExit(f"observability security regression: {service} is not isolated on the observability network")
PY

echo "observability security regression tests passed"
