#!/usr/bin/env bash
set -euo pipefail

TEST_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
RECON_DIR="$(cd -- "$TEST_DIR/.." && pwd)"

make_stub() {
    local path="$1" name="$2"
    cat > "$path"
    chmod +x "$path"
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT
mkdir -p "$tmp_dir/bin" "$tmp_dir/nuclei-templates/http/exposures" \
    "$tmp_dir/nuclei-templates/http/misconfiguration" \
    "$tmp_dir/nuclei-templates/http/exposed-panels" \
    "$tmp_dir/nuclei-templates/http/technologies" \
    "$tmp_dir/nuclei-templates/network"

cat > "$tmp_dir/bin/dnsx" <<'STUB'
#!/usr/bin/env bash
echo "dnsx $*" >> "$SCAN_LOG"
out=""
input=""
while (($#)); do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -l) input="$2"; shift 2 ;;
    *) shift ;;
  esac
done
if [[ -n "$out" && -s "$input" ]]; then
  while IFS= read -r host; do printf '{"host":"%s","a":["192.0.2.10"]}\n' "$host"; done < "$input" > "$out"
else
  : > "${out:-/dev/null}"
fi
STUB
chmod +x "$tmp_dir/bin/dnsx"

cat > "$tmp_dir/bin/httpx" <<'STUB'
#!/usr/bin/env bash
echo "httpx $*" >> "$SCAN_LOG"
out=""
input=""
while (($#)); do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -l) input="$2"; shift 2 ;;
    *) shift ;;
  esac
done
if [[ -n "$out" && -s "$input" ]]; then
  : > "$out"
  while IFS= read -r host; do printf '{"url":"http://%s","technologies":["test"]}\n' "$host" >> "$out"; done < "$input"
elif [[ -n "$out" ]]; then
  : > "$out"
fi
STUB
chmod +x "$tmp_dir/bin/httpx"

cat > "$tmp_dir/bin/naabu" <<'STUB'
#!/usr/bin/env bash
echo "naabu $*" >> "$SCAN_LOG"
out=""
input=""
while (($#)); do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    -l) input="$2"; shift 2 ;;
    *) shift ;;
  esac
done
if [[ -n "$out" && -s "$input" ]]; then
  while IFS= read -r host; do printf '%s:80\n' "$host"; done < "$input" > "$out"
elif [[ -n "$out" ]]; then
  : > "$out"
fi
STUB
chmod +x "$tmp_dir/bin/naabu"

cat > "$tmp_dir/bin/nuclei" <<'STUB'
#!/usr/bin/env bash
echo "nuclei $*" >> "$SCAN_LOG"
out=""
while (($#)); do
  [[ "$1" == "-je" ]] && { out="$2"; shift 2; continue; }
  shift
done
[[ -n "$out" ]] && : > "$out"
STUB
chmod +x "$tmp_dir/bin/nuclei"

run_pipeline() {
    local pipeline="$1" output_dir="$2"
    SCAN_LOG="$tmp_dir/scan.log" \
    NUCLEI_TEMPLATES_DIR="$tmp_dir/nuclei-templates" \
    PATH="$tmp_dir/bin:/usr/bin:/bin" \
        bash "$pipeline" --no-subdomain -m fast \
        -s "$tmp_dir/scope.txt" -o "$output_dir" evil.test \
        > "$output_dir.stdout" 2>&1
}

for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"

    printf 'other.test\n' > "$tmp_dir/scope.txt"
    : > "$tmp_dir/scan.log"
    if ! run_pipeline "$pipeline" "$tmp_dir/out-excluded-$name"; then
        echo "$name failed instead of completing with zero in-scope hosts" >&2
        cat "$tmp_dir/out-excluded-$name.stdout" >&2
        exit 1
    fi
    if grep -qE '^(dnsx|naabu|httpx|nuclei) ' "$tmp_dir/scan.log"; then
        echo "$name invoked a scanner for an out-of-scope target" >&2
        cat "$tmp_dir/scan.log" >&2
        exit 1
    fi

    printf 'evil.test\n' > "$tmp_dir/scope.txt"
    : > "$tmp_dir/scan.log"
    if ! run_pipeline "$pipeline" "$tmp_dir/out-included-$name"; then
        echo "$name failed for an in-scope target" >&2
        cat "$tmp_dir/out-included-$name.stdout" >&2
        exit 1
    fi
    if ! grep -q '^httpx ' "$tmp_dir/scan.log"; then
        echo "$name did not probe the in-scope target" >&2
        cat "$tmp_dir/scan.log" >&2
        exit 1
    fi

done


# Literal IP targets bypass DNS resolution in v2 but still scan when in scope.
printf '198.51.100.7
' > "$tmp_dir/scope.txt"
: > "$tmp_dir/scan.log"
if ! SCAN_LOG="$tmp_dir/scan.log"     PATH="$tmp_dir/bin:/usr/bin:/bin"     bash "$RECON_DIR/recon-pipeline-v2.sh" -m fast     -s "$tmp_dir/scope.txt" -o "$tmp_dir/out-v2-ip" 198.51.100.7     > "$tmp_dir/v2-ip.stdout" 2>&1; then
    echo "recon-pipeline-v2 failed for an in-scope literal IP target" >&2
    cat "$tmp_dir/v2-ip.stdout" >&2
    exit 1
fi
if ! grep -q '^httpx ' "$tmp_dir/scan.log"; then
    echo "recon-pipeline-v2 did not probe an in-scope literal IP target" >&2
    cat "$tmp_dir/scan.log" >&2
    exit 1
fi
if grep -q '^dnsx ' "$tmp_dir/scan.log"; then
    echo "recon-pipeline-v2 sent a literal IP target to the DNS resolver" >&2
    cat "$tmp_dir/scan.log" >&2
    exit 1
fi

printf 'other.test
' > "$tmp_dir/scope.txt"
: > "$tmp_dir/scan.log"
if ! SCAN_LOG="$tmp_dir/scan.log"     PATH="$tmp_dir/bin:/usr/bin:/bin"     bash "$RECON_DIR/recon-pipeline-v2.sh" -m fast     -s "$tmp_dir/scope.txt" -o "$tmp_dir/out-v2-ip-excluded" 198.51.100.7     > "$tmp_dir/v2-ip-excluded.stdout" 2>&1; then
    echo "recon-pipeline-v2 failed instead of skipping an out-of-scope literal IP" >&2
    cat "$tmp_dir/v2-ip-excluded.stdout" >&2
    exit 1
fi
if grep -qE '^(naabu|httpx) ' "$tmp_dir/scan.log"; then
    echo "recon-pipeline-v2 scanned an out-of-scope literal IP target" >&2
    cat "$tmp_dir/scan.log" >&2
    exit 1
fi

for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    if bash "$pipeline" --no-subdomain -m fast 'evil;touch-should-not-run' >/dev/null 2>&1; then
        echo "$(basename "$pipeline") accepted shell metacharacters in a target" >&2
        exit 1
    fi
done

if bash "$RECON_DIR/recon-pipeline-v2.sh" --no-subdomain -m fast 'evil/../bad' >/dev/null 2>&1; then
    echo "recon-pipeline-v2 accepted a traversal-like target" >&2
    exit 1
fi
if bash "$RECON_DIR/recon-pipeline-v3.sh" --no-subdomain -m fast 'evil/../bad' >/dev/null 2>&1; then
    echo "recon-pipeline-v3 accepted a traversal-like target" >&2
    exit 1
fi
if bash "$RECON_DIR/recon-pipeline-v3.sh" --no-subdomain -m fast --ip '192.0.2.1/../bad' evil.test >/dev/null 2>&1; then
    echo "recon-pipeline-v3 accepted a traversal-like IP target" >&2
    exit 1
fi

if NUCLEI_TEMPLATES_DIR="$tmp_dir/missing-templates" \
    PATH="$tmp_dir/bin:/usr/bin:/bin" \
    bash "$RECON_DIR/recon-pipeline-v3.sh" --no-subdomain -m fast \
    -o "$tmp_dir/out-missing-templates" evil.test \
    > "$tmp_dir/missing-templates.stdout" 2>&1; then
    echo "recon-pipeline-v3 ran with missing nuclei templates" >&2
    exit 1
fi
if ! grep -q 'Nuclei template directory not found' "$tmp_dir/missing-templates.stdout"; then
    echo "missing-template error was not explicit" >&2
    cat "$tmp_dir/missing-templates.stdout" >&2
    exit 1
fi

printf 'allowed.test
!198.51.100.7
' > "$tmp_dir/scope.txt"
if NUCLEI_TEMPLATES_DIR="$tmp_dir/nuclei-templates"     PATH="$tmp_dir/bin:/usr/bin:/bin"     bash "$RECON_DIR/recon-pipeline-v3.sh" --no-subdomain -m fast --ip 198.51.100.7     -s "$tmp_dir/scope.txt" -o "$tmp_dir/out-excluded-ip"     > "$tmp_dir/excluded-ip.stdout" 2>&1; then
    echo "recon-pipeline-v3 scanned an explicitly excluded direct IP target" >&2
    exit 1
fi
if ! grep -q 'outside the scan scope' "$tmp_dir/excluded-ip.stdout"; then
    echo "excluded direct IP failure was not explicit" >&2
    cat "$tmp_dir/excluded-ip.stdout" >&2
    exit 1
fi

printf '198.51.100.7
' > "$tmp_dir/scope.txt"
SCAN_LOG="$tmp_dir/scan.log" NUCLEI_TEMPLATES_DIR="$tmp_dir/nuclei-templates" PATH="$tmp_dir/bin:/usr/bin:/bin"     bash "$RECON_DIR/recon-pipeline-v3.sh" --no-subdomain -m fast --ip 198.51.100.7     -s "$tmp_dir/scope.txt" -o "$tmp_dir/out-included-ip"     > "$tmp_dir/included-ip.stdout" 2>&1 || {
        echo "recon-pipeline-v3 rejected an in-scope direct IP target" >&2
        cat "$tmp_dir/included-ip.stdout" >&2
        exit 1
    }
if ! grep -q '^httpx ' "$tmp_dir/scan.log"; then
    echo "recon-pipeline-v3 did not probe the in-scope direct IP target" >&2
    cat "$tmp_dir/scan.log" >&2
    exit 1
fi


# A domain that resolves into an excluded CIDR must not be scanned even when
# its hostname itself is in scope. Conversely, CIDR-positive scope is decided
# after resolution rather than silently dropping every hostname beforehand.
printf 'evil.test
!192.0.2.0/24
' > "$tmp_dir/scope.txt"
: > "$tmp_dir/scan.log"
for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"
    if ! run_pipeline "$pipeline" "$tmp_dir/out-cidr-excluded-$name"; then
        echo "$name failed instead of completing with no in-scope resolved hosts" >&2
        cat "$tmp_dir/out-cidr-excluded-$name.stdout" >&2
        exit 1
    fi
    if grep -qE '^(naabu|httpx|nuclei) ' "$tmp_dir/scan.log"; then
        echo "$name scanned a host resolving into an excluded CIDR" >&2
        cat "$tmp_dir/scan.log" >&2
        exit 1
    fi
    : > "$tmp_dir/scan.log"
done

printf '192.0.2.0/24
' > "$tmp_dir/scope.txt"
for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"
    : > "$tmp_dir/scan.log"
    if ! run_pipeline "$pipeline" "$tmp_dir/out-cidr-included-$name"; then
        echo "$name failed for a host resolving inside positive CIDR scope" >&2
        cat "$tmp_dir/out-cidr-included-$name.stdout" >&2
        exit 1
    fi
    if ! grep -q '^httpx ' "$tmp_dir/scan.log"; then
        echo "$name dropped a host resolving inside positive CIDR scope" >&2
        cat "$tmp_dir/scan.log" >&2
        exit 1
    fi
done

printf '198.51.100.0/24
' > "$tmp_dir/scope.txt"
for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"
    : > "$tmp_dir/scan.log"
    if ! run_pipeline "$pipeline" "$tmp_dir/out-cidr-unmatched-$name"; then
        echo "$name failed instead of completing outside positive CIDR scope" >&2
        cat "$tmp_dir/out-cidr-unmatched-$name.stdout" >&2
        exit 1
    fi
    if grep -qE '^(naabu|httpx|nuclei) ' "$tmp_dir/scan.log"; then
        echo "$name scanned a host outside positive CIDR scope" >&2
        cat "$tmp_dir/scan.log" >&2
        exit 1
    fi
done

for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"
    symlink_out="$tmp_dir/out-symlink-$name"
    mkdir -p "$symlink_out"
    printf 'sensitive
' > "$tmp_dir/sensitive-$name"
    ln -s "$tmp_dir/sensitive-$name" "$symlink_out/pipeline.log"
    printf 'evil.test
' > "$tmp_dir/scope.txt"
    if SCAN_LOG="$tmp_dir/scan.log"         NUCLEI_TEMPLATES_DIR="$tmp_dir/nuclei-templates"         PATH="$tmp_dir/bin:/usr/bin:/bin"         bash "$pipeline" --no-subdomain -m fast         -s "$tmp_dir/scope.txt" -o "$symlink_out" evil.test         > "$symlink_out.stdout" 2>&1; then
        echo "$name wrote into an output directory containing a symlink" >&2
        exit 1
    fi
    if ! grep -q 'contains symlinks' "$symlink_out.stdout"; then
        echo "$name did not report the unsafe output symlink explicitly" >&2
        cat "$symlink_out.stdout" >&2
        exit 1
    fi
    [[ "$(cat "$tmp_dir/sensitive-$name")" == sensitive ]] || {
        echo "$name followed the pre-placed output symlink" >&2
        exit 1
    }
done


for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    name="$(basename "$pipeline")"
    if bash "$pipeline" --mode >"$tmp_dir/missing-value-$name.out" 2>&1; then
        echo "$name accepted --mode without a value" >&2
        exit 1
    fi
    if ! grep -q 'Missing value for --mode' "$tmp_dir/missing-value-$name.out"; then
        echo "$name did not report the missing option value explicitly" >&2
        cat "$tmp_dir/missing-value-$name.out" >&2
        exit 1
    fi
done


for pipeline in "$RECON_DIR/recon-pipeline-v2.sh" "$RECON_DIR/recon-pipeline-v3.sh"; do
    if grep -q 'github.com/\${ORG}' "$pipeline"; then
        echo "$pipeline still treats a target prefix as a GitHub organization URL" >&2
        exit 1
    fi
    if ! grep -q -- '--secrets-source' "$pipeline"; then
        echo "$pipeline does not expose explicit local secret-scan source selection" >&2
        exit 1
    fi
done

if ! grep -q -- '-disable-redirects' "$RECON_DIR/recon-pipeline-v3.sh"; then
    echo "recon-pipeline-v3.sh does not disable nuclei redirect following inside the scoped boundary" >&2
    exit 1
fi

if ! grep -q -- 'webanalyze -apps "$WEBANALYZE_APPS"' "$RECON_DIR/recon-pipeline-v2.sh"; then
    echo "recon-pipeline-v2.sh does not pass an explicit webanalyze database path" >&2
    exit 1
fi

for pipeline in recon-pipeline-v2.sh recon-pipeline-v3.sh; do
    if ! grep -q -- '--cloud              Enable keyword-based cloud asset discovery' "$RECON_DIR/$pipeline"; then
        echo "$pipeline does not make out-of-scope cloud enumeration explicit opt-in" >&2
        exit 1
    fi
    if ! grep -q 'ENABLE_CLOUD=false' "$RECON_DIR/$pipeline"; then
        echo "$pipeline still enables cloud enumeration by default" >&2
        exit 1
    fi
done


grep -F 'SECLISTS_DIR' "$RECON_DIR/recon-pipeline-v3.sh" >/dev/null || { echo "recon v3 lacks configurable SecLists location" >&2; exit 1; }
grep -F '/usr/share/seclists' "$RECON_DIR/recon-pipeline-v3.sh" >/dev/null || { echo "recon v3 lacks portable distro SecLists discovery" >&2; exit 1; }

echo "recon pipeline scope regression tests passed"
