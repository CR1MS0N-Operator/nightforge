#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
fail() { echo "container security regression: $*" >&2; exit 1; }

toolbox="$ROOT/modules/container/toolbox/Containerfile"
grep -Fqx 'SHELL ["/bin/bash", "-lc"]' "$toolbox" || fail 'toolbox shell must be bash -lc so derived RUN commands execute'
grep -Eq '^FROM archlinux:base@sha256:[0-9a-f]{64}$' "$toolbox" || fail 'Arch base image is not pinned by digest'

for profile in web re ad; do
  containerfile="$ROOT/modules/container/$profile/Containerfile"
  grep -Fx 'ARG TOOLBOX_IMAGE=localhost/offsec-toolbox:0.1.0' "$containerfile" >/dev/null || fail "$profile does not use the portable local toolbox image reference"
  requirements="$ROOT/modules/container/$profile/requirements.txt"
  [[ -f "$requirements" ]] || fail "$profile requirements.txt is missing"
  grep -F "modules/container/$profile/requirements.txt" "$containerfile" >/dev/null || fail "$profile Containerfile does not install its pinned requirements"
  python3 /dev/stdin "$requirements" <<'PYREQ'
import re
import sys
from pathlib import Path

path = Path(sys.argv[1])
entries = 0
hashes = 0
for number, raw in enumerate(path.read_text().splitlines(), 1):
    line = raw.strip()
    if not line or line.startswith('#'):
        continue
    if line.startswith('--hash=sha256:'):
        digest = line.removeprefix('--hash=sha256:').rstrip('\\').strip()
        if not re.fullmatch(r'[0-9a-f]{64}', digest):
            print(f'{path}:{number}: malformed sha256 hash', file=sys.stderr)
            sys.exit(1)
        hashes += 1
        continue
    if re.match(r'^[A-Za-z0-9_.-]+==[A-Za-z0-9.+*!_-]+\s*\\?$', line):
        if entries and hashes == 0:
            print(f'{path}: dependency entry before line {number} has no hashes', file=sys.stderr)
            sys.exit(1)
        entries += 1
        hashes = 0
        continue
    print(f'{path}:{number}: unpinned or unsupported requirement line: {line}', file=sys.stderr)
    sys.exit(1)
if entries == 0 or hashes == 0:
    print(f'{path}: requirements are not hash-locked', file=sys.stderr)
    sys.exit(1)
PYREQ
  if grep -Eq '@latest|yay|builduser' "$containerfile"; then
    fail "$profile Containerfile contains unpinned latest or AUR-helper installation"
  fi
  if grep -Eq 'pacman -Sy[[:space:]]' "$containerfile"; then
    fail "$profile Containerfile refreshes pacman databases without a full system upgrade"
  fi
  grep -F 'pacman -Syu --noconfirm' "$containerfile" >/dev/null || fail "$profile Containerfile does not fully upgrade before installing packages"
done

if grep -q 'network=host\|NET_ADMIN' "$ROOT/cmd/containerctl/main.go"; then
  fail 'containerctl grants host networking or NET_ADMIN'
fi
grep -F -- '--cap-drop=ALL' "$ROOT/cmd/containerctl/main.go" >/dev/null || fail 'containerctl does not drop all capabilities'
grep -F -- '--cap-add=NET_RAW' "$ROOT/cmd/containerctl/main.go" >/dev/null || fail 'containerctl does not scope capability add-back to NET_RAW'
grep -F -- '--security-opt=no-new-privileges' "$ROOT/cmd/containerctl/main.go" >/dev/null || fail 'containerctl lacks no-new-privileges'
grep -F 'rm -f /usr/bin/captree' "$ROOT/modules/container/toolbox/Containerfile" >/dev/null || fail 'toolbox keeps the unused captree Go binary and its stale runtime CVE surface'
if grep -R -- '--overwrite' "$ROOT/modules/container"/*"/Containerfile" >/dev/null 2>&1; then
  fail 'Containerfiles use pacman overwrite instead of enforcing package file ownership'
fi
grep -F 'chmod 700 "$E" "$L" "$N" "$X"' "$ROOT/modules/container/scripts/toolbox-engage.sh" >/dev/null || fail 'toolbox engagement mounts are not owner-only'
grep -F -- '--no-user-install' "$ROOT/modules/container/re/Containerfile" >/dev/null || fail 'one_gadget must install system-wide so the operator user can execute it'
re_container="$ROOT/modules/container/re/Containerfile"
grep -F 'sha256sum -c -' "$re_container" >/dev/null || fail 'RE image does not checksum pinned Ruby gems before install'
grep -F '198b16f086f3acf52b48452d3c346f1654d9a265339c51c92c3347f5ee44177b  one_gadget-2.1.1.gem' "$re_container" >/dev/null || fail 'one_gadget gem pin lost its SHA-256 verification'

ad_container="$ROOT/modules/container/ad/Containerfile"
grep -F 'ln -s "/usr/bin/$tool.py" "/usr/local/bin/impacket-$tool"' "$ad_container" >/dev/null || fail 'AD image does not provide impacket-prefixed command aliases'
grep -F 'test -x /usr/local/bin/impacket-GetUserSPNs' "$ad_container" >/dev/null || fail 'AD image does not verify the impacket command alias'

for gem_pin in 'logger -v 1.7.0' 'bindata -v 3.0.1' 'elftools -v 2.2.0' 'one_gadget -v 2.1.1'; do
  grep -F "gem fetch $gem_pin" "$re_container" >/dev/null || fail "missing pinned gem fetch: $gem_pin"
done
for gem_file in 'logger-1.7.0.gem' 'bindata-3.0.1.gem' 'elftools-2.2.0.gem' 'one_gadget-2.1.1.gem'; do
  grep -F "gem install --local $gem_file" "$re_container" >/dev/null || fail "missing local verified gem install: $gem_file"
done

web_container="$ROOT/modules/container/web/Containerfile"
manifest="$ROOT/modules/container/web/go-tools.txt"
helper="$ROOT/modules/container/scripts/install-go-tools.sh"
[[ -f "$manifest" ]] || fail 'web Go tool manifest is missing'
[[ -x "$helper" ]] || fail 'Go tool installer is missing or not executable'
grep -F 'install-go-tools.sh /tmp/go-tools.txt /usr/local/bin' "$web_container" >/dev/null || fail 'web Containerfile does not use the pinned Go tool manifest'
grep -F 'pacman -Rns --noconfirm base-devel go' "$web_container" >/dev/null || fail 'web image must remove the Go build toolchain after compiling pinned tools'
if grep -Eq 'go install .+@|webanalyze -update' "$web_container"; then
  fail 'web Containerfile contains direct unpinned tool installation or runtime database update'
fi
grep -F '/usr/local/share/webanalyze/technologies.json' "$web_container" >/dev/null || fail 'webanalyze technologies database is not installed at a pinned module version'
grep -F 'git -C /opt/cloud_enum checkout 21af4f9b0899bebb8f0b6dd4c0839eec33d2bb19' "$web_container" >/dev/null || fail 'cloud_enum is not pinned to an immutable commit'
grep -F -- '--no-deps --no-build-isolation /opt/cloud_enum' "$web_container" >/dev/null || fail 'cloud_enum install may resolve unpinned build or runtime dependencies'

python3 /dev/stdin "$manifest" <<'PYEOF'
import re
import sys
from pathlib import Path

version_re = re.compile(r'^v\d+(\.\d+){0,2}([-+][A-Za-z0-9._-]+)?$')
module_re = re.compile(r'^[A-Za-z0-9][A-Za-z0-9./_+-]*[A-Za-z0-9]$')
rows = []
for number, raw in enumerate(Path(sys.argv[1]).read_text().splitlines(), 1):
    if not raw.strip() or raw.startswith('#'):
        continue
    parts = raw.split()
    if len(parts) != 5:
        print(f'container security regression: malformed go-tools line {number}', file=sys.stderr)
        sys.exit(1)
    module, version, package, binary, overrides = parts
    for label, value in [('module', module), ('package', package)]:
        if not module_re.match(value):
            print(f'container security regression: invalid {label} on line {number}', file=sys.stderr)
            sys.exit(1)
    if not version_re.match(version) or not re.match(r'^[A-Za-z0-9._-]+$', binary):
        print(f'container security regression: invalid version or binary on line {number}', file=sys.stderr)
        sys.exit(1)
    rows.append((module, version, binary, overrides))

if {row[2] for row in rows} != {'amass', 'naabu', 'httpx', 'dnsx', 'ffuf', 'webanalyze', 'gitleaks'}:
    print('container security regression: Go tool manifest does not pin the expected reconnaissance tools', file=sys.stderr)
    sys.exit(1)
for module, version, binary, overrides in rows:
    if module in {'github.com/projectdiscovery/naabu/v2', 'github.com/projectdiscovery/httpx'} and 'golang.org/x/net@v0.64.0' not in overrides:
        print(f'container security regression: {binary} lacks the x/net vulnerability override', file=sys.stderr)
        sys.exit(1)
    for override in filter(None, overrides.split(',')):
        if override == '-':
            continue
        override_module, separator, override_version = override.rpartition('@')
        if not separator or not module_re.match(override_module) or not version_re.match(override_version):
            print(f'container security regression: invalid dependency override {override}', file=sys.stderr)
            sys.exit(1)
PYEOF

echo "container security regression tests passed"
