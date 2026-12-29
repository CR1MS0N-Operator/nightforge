#!/bin/bash
# Modern Reconnaissance Pipeline v2.1
# Based on: Jason Haddix TBHM v4 Methodology
# Features: Scope management, port filtering, exclusions
# Tools: amass, naabu, httpx, dnsx, ffuf, webanalyze, gitleaks, cloud_enum

set -euo pipefail
umask 077

RECON_SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=scope-filter-lib.sh
source "$RECON_SCRIPT_DIR/scope-filter-lib.sh"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Banner
echo -e "${BLUE}"
cat << 'EOF'
╔═══════════════════════════════════════════════════════════╗
║          Modern Recon Pipeline v2.1                      ║
║          Methodology: TBHM v4 (Jason Haddix)             ║
║          Feature: Scope Management                       ║
╚═══════════════════════════════════════════════════════════╝
EOF
echo -e "${NC}"

# Usage
usage() {
    cat << EOF
Usage: $0 [OPTIONS] <target>

OPTIONS:
    -m, --mode           Recon mode (fast|balanced|deep) [default: balanced]
    -o, --output         Output directory [default: ./recon-<target>]
    -p, --ports          Port list (e.g., "80,443,8080" or "1-1000") [default: mode-dependent]
    -s, --scope          Scope file (one domain/IP per line)
    -e, --exclude        Exclusion file (out-of-scope hosts)
    --no-subdomain       Skip subdomain enumeration
    --cloud              Enable keyword-based cloud asset discovery (outside strict host scope; opt-in)
    --no-cloud           Skip cloud asset discovery [default]
    --no-content         Skip content discovery (even in deep mode)
    --no-secrets         Skip secret scanning
    --secrets-source     Local file, directory, or git repository to scan with gitleaks
    -r, --rate-limit     Rate limit for port scanning (packets/sec) [default: auto]
    -h, --help           Show this help message

MODES:
    fast        Passive subdomain enum + quick port scan (15-30 min)
    balanced    Active subdomain enum + full port scan + HTTP probing (1-2 hrs)
    deep        Everything + content discovery + optional local secret scanning (4-8 hrs)

SCOPE MANAGEMENT:
    --scope FILE        Only scan domains/IPs in this file (one per line)
    --exclude FILE      Skip domains/IPs in this file (out-of-scope)
    --ports LIST        Custom port list (overrides mode defaults)
    --no-subdomain      Don't enumerate subdomains (use target only)
    --cloud             Search cloud assets by keyword (outside strict host scope; opt-in)
    --no-cloud          Don't search for cloud assets [default]

EXAMPLES:
    # Basic scan
    $0 target.com

    # Fast scan on specific ports only
    $0 -m fast -p "80,443,8080,8443" target.com

    # Bug bounty with scope file
    $0 -m balanced --scope inscope.txt --exclude outofscope.txt target.com

    # Pentest with cloud asset keyword search explicitly enabled
    $0 -m deep --cloud --no-secrets target.com

    # Single host, specific ports
    $0 --no-subdomain -p "22,80,443" single-host.target.com

SCOPE FILE FORMAT:
    target.com
    *.target.com
    192.168.X.0/24
    !exclude.target.com  # Lines starting with ! are excluded

PHASES:
    1. Asset Discovery (subdomains, DNS, cloud assets)
    2. Service Discovery (ports, HTTP services)
    3. Deep Enumeration (content, tech stack, local secrets)
    4. Reporting (consolidated findings)

SECURITY:
    - Respects scope boundaries
    - Excludes out-of-scope assets automatically
    - Rate limiting to avoid detection
    - Safe defaults for production environments
EOF
    exit 1
}

# Default values
MODE="balanced"
OUTPUT_DIR=""
CUSTOM_PORTS=""
SCOPE_FILE=""
EXCLUDE_FILE=""
SKIP_SUBDOMAIN=false
ENABLE_CLOUD=false
SKIP_CLOUD=false
SKIP_CONTENT=false
SKIP_SECRETS=false
RATE_LIMIT=""
SECRETS_SOURCE=""
WEBANALYZE_APPS="${WEBANALYZE_APPS:-/usr/local/share/webanalyze/technologies.json}"

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -m|--mode|-o|--output|-p|--ports|-s|--scope|-e|--exclude|-r|--rate-limit|--secrets-source)
            if [[ $# -lt 2 ]]; then
                echo "Missing value for $1" >&2
                exit 2
            fi
            ;;
    esac
    case $1 in
        -m|--mode)
            MODE="$2"
            shift 2
            ;;
        -o|--output)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        -p|--ports)
            CUSTOM_PORTS="$2"
            shift 2
            ;;
        -s|--scope)
            SCOPE_FILE="$2"
            shift 2
            ;;
        -e|--exclude)
            EXCLUDE_FILE="$2"
            shift 2
            ;;
        --no-subdomain)
            SKIP_SUBDOMAIN=true
            shift
            ;;
        --cloud)
            ENABLE_CLOUD=true
            SKIP_CLOUD=false
            shift
            ;;
        --no-cloud)
            ENABLE_CLOUD=false
            SKIP_CLOUD=true
            shift
            ;;
        --no-content)
            SKIP_CONTENT=true
            shift
            ;;
        --no-secrets)
            SKIP_SECRETS=true
            shift
            ;;
        --secrets-source)
            SECRETS_SOURCE="$2"
            shift 2
            ;;
        -r|--rate-limit)
            RATE_LIMIT="$2"
            shift 2
            ;;
        -h|--help)
            usage
            ;;
        -*)
            echo -e "${RED}[ERROR]${NC} Unknown option: $1"
            usage
            ;;
        *)
            TARGET="$1"
            shift
            ;;
    esac
done

# Validate target and mode before creating output or invoking scanners. The
# target is embedded in default output paths and report filenames, so path
# separators, whitespace, backslashes, and control characters are rejected.
if [ -z "${TARGET:-}" ]; then
    echo -e "${RED}[ERROR]${NC} Target domain required"
    usage
fi
if [[ "$TARGET" =~ [[:cntrl:][:space:]] || "$TARGET" == */* || "$TARGET" == *\\* || ! "$TARGET" =~ ^[A-Za-z0-9._:-]+$ ]]; then
    echo -e "${RED}[ERROR]${NC} Invalid target: use a domain, hostname, or IP address without path or shell metacharacters"
    exit 2
fi
case "$MODE" in
    fast|balanced|deep) ;;
    *)
        echo -e "${RED}[ERROR]${NC} Invalid mode: $MODE (use fast, balanced, or deep)"
        exit 2
        ;;
esac
TARGET_IS_IP=false
if python3 -c 'import ipaddress, sys; ipaddress.ip_address(sys.argv[1])' "$TARGET" >/dev/null 2>&1; then
    TARGET_IS_IP=true
    # Subdomain enumeration is meaningless for a literal address. The pipeline
    # still passes it through the same scope filter before scanning.
    SKIP_SUBDOMAIN=true
fi

if [ -n "$RATE_LIMIT" ] && [[ ! "$RATE_LIMIT" =~ ^[0-9]+$ ]]; then
    echo -e "${RED}[ERROR]${NC} Rate limit must be numeric"
    exit 2
fi
if [ -n "$CUSTOM_PORTS" ] && [[ ! "$CUSTOM_PORTS" =~ ^[0-9,-]+$ ]]; then
    echo -e "${RED}[ERROR]${NC} Custom ports may contain only digits, commas, and ranges"
    exit 2
fi
for boundary_file in "$SCOPE_FILE" "$EXCLUDE_FILE"; do
    if [ -n "$boundary_file" ] && [ ! -f "$boundary_file" ]; then
        echo -e "${RED}[ERROR]${NC} Scope/exclusion file is not readable: $boundary_file"
        exit 2
    fi
done


if [ -n "$SECRETS_SOURCE" ] && [ ! -e "$SECRETS_SOURCE" ]; then
    echo -e "${RED}[ERROR]${NC} Secret scan source is not readable: $SECRETS_SOURCE"
    exit 2
fi


required_tools=(python3 dnsx httpx jq)
[ "$SKIP_SUBDOMAIN" = false ] && required_tools+=(amass)
if [ "$MODE" = "deep" ]; then
    required_tools+=(rustscan)
else
    required_tools+=(naabu)
fi
[ "$ENABLE_CLOUD" = true ] && [ "$SKIP_CLOUD" = false ] && { [ "$MODE" = "balanced" ] || [ "$MODE" = "deep" ]; } && required_tools+=(cloud_enum)
[ "$MODE" = "deep" ] && required_tools+=(webanalyze)
if [ "$MODE" = "deep" ] && [ ! -r "$WEBANALYZE_APPS" ]; then
    echo -e "${RED}[ERROR]${NC} webanalyze technology database not readable: $WEBANALYZE_APPS"
    exit 2
fi
[ "$MODE" = "deep" ] && [ "$SKIP_CONTENT" = false ] && required_tools+=(ffuf)
[ "$MODE" = "deep" ] && [ "$SKIP_SECRETS" = false ] && [ -n "$SECRETS_SOURCE" ] && required_tools+=(gitleaks)

missing_tools=()
for tool in "${required_tools[@]}"; do
    command -v "$tool" >/dev/null 2>&1 || missing_tools+=("$tool")
done
if ((${#missing_tools[@]})); then
    echo -e "${RED}[ERROR]${NC} Missing required recon tool(s): ${missing_tools[*]}"
    echo "Install the missing tool(s) or choose a mode/flags that do not require them."
    exit 2
fi

# Set output directory
if [ -z "$OUTPUT_DIR" ]; then
    OUTPUT_DIR="./recon-${TARGET}"
fi

# Create output structure
if [ -L "$OUTPUT_DIR" ]; then
    echo -e "${RED}[ERROR]${NC} Output directory must not be a symlink: $OUTPUT_DIR"
    exit 2
fi
mkdir -p "$OUTPUT_DIR"/{subdomains,dns,ports,http,content,tech,secrets,cloud,scope}
if [ -n "$(find "$OUTPUT_DIR" -type l -print -quit 2>/dev/null)" ]; then
    echo -e "${RED}[ERROR]${NC} Output directory contains symlinks; refusing to write scan results into an unsafe directory: $OUTPUT_DIR"
    exit 2
fi

echo -e "${GREEN}[*]${NC} Target: ${TARGET}"
echo -e "${GREEN}[*]${NC} Mode: ${MODE}"
echo -e "${GREEN}[*]${NC} Output: ${OUTPUT_DIR}"

# Display scope configuration
if [ -n "$SCOPE_FILE" ]; then
    echo -e "${YELLOW}[*]${NC} Scope file: ${SCOPE_FILE}"
fi
if [ -n "$EXCLUDE_FILE" ]; then
    echo -e "${YELLOW}[*]${NC} Exclusion file: ${EXCLUDE_FILE}"
fi
if [ -n "$CUSTOM_PORTS" ]; then
    echo -e "${YELLOW}[*]${NC} Custom ports: ${CUSTOM_PORTS}"
fi
if [ "$SKIP_SUBDOMAIN" = true ]; then
    echo -e "${YELLOW}[*]${NC} Subdomain enumeration: SKIPPED"
fi
if [ "$SKIP_CLOUD" = true ]; then
    echo -e "${YELLOW}[*]${NC} Cloud enumeration: SKIPPED"
fi
echo ""

# Logging
LOGFILE="$OUTPUT_DIR/pipeline.log"
exec > >(tee -a "$LOGFILE")
exec 2>&1

# Start time
START_TIME=$(date +%s)

# Initialize counters
SUBDOMAIN_COUNT=0
RESOLVED_COUNT=0
PORT_COUNT=0
HTTP_COUNT=0
TECH_COUNT=0
CLOUD_COUNT=0
INSCOPE_COUNT=0
EXCLUDED_COUNT=0

# Function: Filter hosts by scope. Filtering is fail-closed: a malformed
# scope boundary or unreadable input aborts instead of scanning everything.
filter_scope_with() {
    local filter_function="$1"
    local input_file="$2"
    local output_file="$3"
    local input_count=0

    if [ -s "$input_file" ]; then
        input_count=$(wc -l < "$input_file")
    fi
    if ! "$filter_function" "$SCOPE_FILE" "$EXCLUDE_FILE" "$input_file" "$output_file"; then
        echo -e "${RED}[ERROR]${NC} Scope filtering failed; aborting rather than scanning out-of-scope assets" >&2
        exit 2
    fi

    INSCOPE_COUNT=$(wc -l < "$output_file" 2>/dev/null || echo 0)
    EXCLUDED_COUNT=$((input_count - INSCOPE_COUNT))
    if [ "$EXCLUDED_COUNT" -lt 0 ]; then
        EXCLUDED_COUNT=0
    fi
}

filter_scope_strict() {
    filter_scope_with scope_filter_file "$@"
}

filter_scope_candidates() {
    filter_scope_with scope_filter_candidates_file "$@"
}

# Filter resolved DNS records by both host and address scope rules. Host-only
# filtering cannot enforce CIDR exclusions because a permissible-looking name
# may resolve outside the authorized boundary.
filter_resolved_scope() {
    local input_json="$1"
    local output_hosts="$2"
    local output_resolved="$3"

    if ! scope_filter_resolved_file "$SCOPE_FILE" "$EXCLUDE_FILE" "$input_json" "$output_hosts" "$output_resolved"; then
        echo -e "${RED}[ERROR]${NC} Resolved-address scope filtering failed; aborting rather than scanning out-of-scope assets" >&2
        exit 2
    fi
}

# ============================================================================
# PHASE 1: ASSET DISCOVERY
# ============================================================================

echo -e "${BLUE}[PHASE 1]${NC} Asset Discovery"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# 1.1 - Subdomain Enumeration
if [ "$SKIP_SUBDOMAIN" = false ]; then
    echo -e "${YELLOW}[1.1]${NC} Subdomain Enumeration (amass)"

    if [ "$MODE" = "fast" ]; then
        echo "  → Running passive enumeration..."
        echo -e "  ${BLUE}ℹ${NC} This may take 2-5 minutes..."
        
        amass enum -d "$TARGET" -passive -o "$OUTPUT_DIR/subdomains/amass-passive.txt" 2>/dev/null &
        AMASS_PID=$!
        
        spin='-\|/'
        i=0
        while kill -0 $AMASS_PID 2>/dev/null; do
            i=$(( (i+1) %4 ))
            printf "\r  %s Enumerating...                      " "${spin:$i:1}"
            sleep .1
        done
        wait "$AMASS_PID" || true
        printf "\r  ✓ Enumeration complete     \n"
        
    elif [ "$MODE" = "balanced" ]; then
        echo "  → Running active enumeration..."
        echo -e "  ${BLUE}ℹ${NC} This may take 10-15 minutes..."
        
        amass enum -d "$TARGET" -active -o "$OUTPUT_DIR/subdomains/amass-active.txt" 2>/dev/null &
        AMASS_PID=$!
        
        spin='-\|/'
        i=0
        while kill -0 $AMASS_PID 2>/dev/null; do
            i=$(( (i+1) %4 ))
            printf "\r  %s Enumerating (active scan)...        " "${spin:$i:1}"
            sleep .1
        done
        wait "$AMASS_PID" || true
        printf "\r  ✓ Enumeration complete               \n"
        
    elif [ "$MODE" = "deep" ]; then
        echo "  → Running active enumeration with brute force..."
        echo -e "  ${BLUE}ℹ${NC} This may take 30-60 minutes..."
        
        amass enum -d "$TARGET" -active -brute -o "$OUTPUT_DIR/subdomains/amass-deep.txt" 2>/dev/null &
        AMASS_PID=$!
        
        spin='-\|/'
        i=0
        elapsed=0
        while kill -0 $AMASS_PID 2>/dev/null; do
            i=$(( (i+1) %4 ))
            elapsed=$((elapsed + 1))
            minutes=$((elapsed / 600))
            printf "\r  %s Enumerating (deep scan) - %sm elapsed..." "${spin:$i:1}" "$minutes"
            sleep .1
        done
        wait "$AMASS_PID" || true
        printf "\r  ✓ Enumeration complete                                \n"
    fi

    # Filter only FQDNs from amass output
    cat "$OUTPUT_DIR"/subdomains/amass-*.txt 2>/dev/null | \
        grep -E '\(FQDN\)' | \
        awk '{print $1}' | \
        sort -u > "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" || true
    grep -Fxq -- "$TARGET" "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" 2>/dev/null || printf '%s\n' "$TARGET" >> "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt"

    # If no subdomains found, add target itself
    if [ ! -s "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" ]; then
        echo "$TARGET" > "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt"
        echo -e "  ${BLUE}ℹ${NC} No subdomains found, using target directly"
    fi

    sort -u "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" -o "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt"

    # Apply scope filtering
    filter_scope_candidates "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" "$OUTPUT_DIR/subdomains/all-subdomains.txt"
    
    SUBDOMAIN_COUNT=$(wc -l < "$OUTPUT_DIR/subdomains/all-subdomains.txt" 2>/dev/null || echo 0)
    echo -e "  ${GREEN}✓${NC} Found ${SUBDOMAIN_COUNT} subdomain(s) in scope"
else
    echo -e "${YELLOW}[1.1]${NC} Subdomain Enumeration"
    echo -e "  ${BLUE}ℹ${NC} SKIPPED (--no-subdomain flag)"
    echo "$TARGET" > "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt"
    filter_scope_candidates "$OUTPUT_DIR/subdomains/all-subdomains-raw.txt" "$OUTPUT_DIR/subdomains/all-subdomains.txt"
    SUBDOMAIN_COUNT=$(wc -l < "$OUTPUT_DIR/subdomains/all-subdomains.txt" 2>/dev/null || echo 0)
fi

# 1.2 - DNS Resolution
echo -e "${YELLOW}[1.2]${NC} DNS Resolution (dnsx)"
if [ -s "$OUTPUT_DIR/subdomains/all-subdomains.txt" ]; then
    if [ "$TARGET_IS_IP" = true ]; then
        # dnsx is a DNS resolver and emits nothing for literal IP input. Direct
        # IP scans do not need resolution, but they still need the enforceable
        # strict scope decision before any port or HTTP scanner runs.
        filter_scope_strict "$OUTPUT_DIR/subdomains/all-subdomains.txt" "$OUTPUT_DIR/dns/live-hosts.txt"
        : > "$OUTPUT_DIR/dns/resolved.txt"
        while IFS= read -r ip_host; do
            printf '%s [%s]\n' "$ip_host" "$ip_host" >> "$OUTPUT_DIR/dns/resolved.txt"
        done < "$OUTPUT_DIR/dns/live-hosts.txt"
    else
        dnsx -l "$OUTPUT_DIR/subdomains/all-subdomains.txt" -a -aaaa -resp -silent -json -omit-raw -o "$OUTPUT_DIR/dns/resolved.jsonl" 2>/dev/null || true
        filter_resolved_scope "$OUTPUT_DIR/dns/resolved.jsonl" "$OUTPUT_DIR/dns/live-hosts.txt" "$OUTPUT_DIR/dns/resolved.txt"
    fi
    RESOLVED_COUNT=$(wc -l < "$OUTPUT_DIR/dns/live-hosts.txt" 2>/dev/null || echo 0)

    if [ "$RESOLVED_COUNT" -gt 0 ]; then
        echo -e "  ${GREEN}✓${NC} Resolved ${RESOLVED_COUNT} in-scope host(s)"
    else
        echo -e "  ${RED}✗${NC} No in-scope domains resolved"
    fi
else
    echo -e "  ${RED}✗${NC} No subdomains to resolve"
fi

# 1.3 - Cloud Asset Discovery
if [ "$ENABLE_CLOUD" = true ] && [ "$SKIP_CLOUD" = false ] && { [ "$MODE" = "balanced" ] || [ "$MODE" = "deep" ]; }; then
    echo -e "${YELLOW}[1.3]${NC} Cloud Asset Discovery (cloud_enum)"
    
    KEYWORD=$(echo "$TARGET" | cut -d'.' -f1)
    
    echo "  → Searching for cloud assets with keyword: ${KEYWORD}"
    cloud_enum -k "$KEYWORD" -l "$OUTPUT_DIR/cloud/findings.txt" --disable-gcp 2>/dev/null || true
    
    if [ -s "$OUTPUT_DIR/cloud/findings.txt" ]; then
        CLOUD_COUNT=$(grep -c "Found" "$OUTPUT_DIR/cloud/findings.txt" 2>/dev/null || echo 0)
        echo -e "  ${GREEN}✓${NC} Found ${CLOUD_COUNT} cloud assets"
    else
        echo -e "  ${BLUE}ℹ${NC} No cloud assets found"
    fi
elif [ "$SKIP_CLOUD" = true ]; then
    echo -e "${YELLOW}[1.3]${NC} Cloud Asset Discovery"
    echo -e "  ${BLUE}ℹ${NC} SKIPPED (default; use --cloud to opt in)"
fi

echo ""

# ============================================================================
# PHASE 2: SERVICE DISCOVERY
# ============================================================================

echo -e "${BLUE}[PHASE 2]${NC} Service Discovery"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# 2.1 - Port Scanning
echo -e "${YELLOW}[2.1]${NC} Port Scanning"

if [ -s "$OUTPUT_DIR/dns/live-hosts.txt" ]; then
    HOST_COUNT=$(wc -l < "$OUTPUT_DIR/dns/live-hosts.txt")
    
    # Determine port list
    if [ -n "$CUSTOM_PORTS" ]; then
        PORT_LIST="$CUSTOM_PORTS"
        echo "  → Using custom port list: ${PORT_LIST}"
    elif [ "$MODE" = "fast" ]; then
        PORT_LIST="top-ports 1000"
    elif [ "$MODE" = "balanced" ]; then
        PORT_LIST="-"  # All ports
    elif [ "$MODE" = "deep" ]; then
        PORT_LIST="-"  # All ports
    fi
    
    if [ "$MODE" = "fast" ] || [ "$MODE" = "balanced" ]; then
        echo "  → Scanning ports (naabu) on ${HOST_COUNT} host(s)..."
        [ "$MODE" = "fast" ] && echo -e "  ${BLUE}ℹ${NC} Estimated time: 1-3 minutes"
        [ "$MODE" = "balanced" ] && echo -e "  ${BLUE}ℹ${NC} Estimated time: 5-10 minutes"
        
        # Build naabu argv as an array — values stay data, never re-parsed as shell code
        naabu_args=(-l "$OUTPUT_DIR/dns/live-hosts.txt" -silent -o "$OUTPUT_DIR/ports/open-ports.txt")

        if [ -n "$CUSTOM_PORTS" ]; then
            naabu_args+=(-p "$CUSTOM_PORTS")
        elif [ "$MODE" = "fast" ]; then
            naabu_args+=(-top-ports 1000)
        else
            naabu_args+=(-p -)
        fi

        if [ -n "$RATE_LIMIT" ]; then
            naabu_args+=(-rate "$RATE_LIMIT")
        fi

        naabu "${naabu_args[@]}" 2>/dev/null &
        NAABU_PID=$!
        
        spin='-\|/'
        i=0
        while kill -0 $NAABU_PID 2>/dev/null; do
            i=$(( (i+1) %4 ))
            printf "\r  %s Scanning ports..." "${spin:$i:1}"
            sleep .1
        done
        wait "$NAABU_PID" || true
        printf "\r  ✓ Port scan complete     \n"
        
    elif [ "$MODE" = "deep" ]; then
        echo "  → Fast port discovery (rustscan) + service detection (nmap)..."
        echo -e "  ${BLUE}ℹ${NC} Estimated time: 10-20 minutes"
        
        current=0
        while IFS= read -r host; do
            current=$((current + 1))
            printf "\r  [%d/%d] Scanning %s..." "$current" "$HOST_COUNT" "$host"
            
            if [ -n "$CUSTOM_PORTS" ]; then
                safe_host="$(scope_safe_filename "$host")"
                rustscan -a "$host" --ulimit 5000 -p "$CUSTOM_PORTS" -- -sV -sC -oN "$OUTPUT_DIR/ports/${safe_host}-nmap.txt" 2>/dev/null || true
            else
                safe_host="$(scope_safe_filename "$host")"
                rustscan -a "$host" --ulimit 5000 -- -sV -sC -oN "$OUTPUT_DIR/ports/${safe_host}-nmap.txt" 2>/dev/null || true
            fi
        done < "$OUTPUT_DIR/dns/live-hosts.txt"
        printf "\n"
        
        grep -h "open" "$OUTPUT_DIR"/ports/*-nmap.txt 2>/dev/null | awk '{print $1}' | sort -u > "$OUTPUT_DIR/ports/open-ports.txt" || true
    fi
    
    PORT_COUNT=$(wc -l < "$OUTPUT_DIR/ports/open-ports.txt" 2>/dev/null || echo 0)
    echo -e "  ${GREEN}✓${NC} Found ${PORT_COUNT} open port(s)"
else
    echo -e "  ${RED}✗${NC} No live hosts to scan"
fi

# 2.2 - HTTP Service Probing
echo -e "${YELLOW}[2.2]${NC} HTTP Service Probing (httpx)"

if [ -s "$OUTPUT_DIR/dns/live-hosts.txt" ]; then
    httpx -l "$OUTPUT_DIR/dns/live-hosts.txt" \
        -tech-detect \
        -status-code \
        -title \
        -json \
        -silent \
        -o "$OUTPUT_DIR/http/http-services.json" 2>/dev/null || true
    
    HTTP_COUNT=$(wc -l < "$OUTPUT_DIR/http/http-services.json" 2>/dev/null || echo 0)
    
    if [ "$HTTP_COUNT" -gt 0 ]; then
        echo -e "  ${GREEN}✓${NC} Found ${HTTP_COUNT} HTTP service(s)"
        jq -r '.url' "$OUTPUT_DIR/http/http-services.json" 2>/dev/null | sort -u > "$OUTPUT_DIR/http/live-urls.txt" || true
    else
        echo -e "  ${BLUE}ℹ${NC} No HTTP services found"
    fi
else
    echo -e "  ${RED}✗${NC} No hosts to probe"
fi

echo ""

# ============================================================================
# PHASE 3: DEEP ENUMERATION
# ============================================================================

if [ "$MODE" = "balanced" ] || [ "$MODE" = "deep" ]; then
    echo -e "${BLUE}[PHASE 3]${NC} Deep Enumeration"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    
    # 3.1 - Technology Stack Detection
    echo -e "${YELLOW}[3.1]${NC} Technology Stack (webanalyze)"
    
    if [ -s "$OUTPUT_DIR/http/live-urls.txt" ]; then
        webanalyze -apps "$WEBANALYZE_APPS" -hosts "$OUTPUT_DIR/http/live-urls.txt" \
            -output json \
            -silent > "$OUTPUT_DIR/tech/tech-stack.json" 2>/dev/null || true
        
        TECH_COUNT=$(jq -r '.matches[].app_name' "$OUTPUT_DIR/tech/tech-stack.json" 2>/dev/null | sort -u | wc -l || echo 0)
        
        if [ "$TECH_COUNT" -gt 0 ]; then
            echo -e "  ${GREEN}✓${NC} Detected ${TECH_COUNT} technologies"
        else
            echo -e "  ${BLUE}ℹ${NC} No technologies detected"
        fi
    else
        echo -e "  ${RED}✗${NC} No URLs to analyze"
    fi
    
    # 3.2 - Content Discovery
    if [ "$MODE" = "deep" ] && [ "$SKIP_CONTENT" = false ] && [ -s "$OUTPUT_DIR/http/live-urls.txt" ]; then
        echo -e "${YELLOW}[3.2]${NC} Content Discovery (ffuf)"
        echo "  → Fuzzing common paths (this may take a while)..."
        
        WORDLIST="/usr/share/wordlists/dirb/common.txt"
        
        if [ -f "$WORDLIST" ]; then
            while IFS= read -r url; do
                domain=$(echo "$url" | awk -F/ '{print $3}')
                safe_domain="$(scope_safe_filename "$domain")"
                ffuf -w "$WORDLIST" \
                    -u "${url}/FUZZ" \
                    -mc 200,301,302,401,403 \
                    -o "$OUTPUT_DIR/content/${safe_domain}-ffuf.json" \
                    -of json \
                    -s \
                    2>/dev/null || true
            done < "$OUTPUT_DIR/http/live-urls.txt"
            
            echo -e "  ${GREEN}✓${NC} Content discovery complete"
        else
            echo -e "  ${YELLOW}⚠${NC} Wordlist not found, skipping"
        fi
    elif [ "$SKIP_CONTENT" = true ]; then
        echo -e "${YELLOW}[3.2]${NC} Content Discovery"
        echo -e "  ${BLUE}ℹ${NC} SKIPPED (--no-content flag)"
    fi
    
    # 3.3 - Local Secret Scanning
    if [ "$MODE" = "deep" ] && [ "$SKIP_SECRETS" = false ]; then
        echo -e "${YELLOW}[3.3]${NC} Local Secret Scanning (gitleaks)"
        
        if [ -n "$SECRETS_SOURCE" ]; then
            echo -e "  → Scanning local source: ${SECRETS_SOURCE}"
            gitleaks detect \
                --source "$SECRETS_SOURCE" \
                --report-path "$OUTPUT_DIR/secrets/gitleaks-report.json" \
                --redact \
                --verbose 2>/dev/null || true

            if [ -s "$OUTPUT_DIR/secrets/gitleaks-report.json" ]; then
                SECRET_COUNT=$(jq length "$OUTPUT_DIR/secrets/gitleaks-report.json" 2>/dev/null || echo 0)
                echo -e "  ${GREEN}✓${NC} Found ${SECRET_COUNT} potential secret(s)"
            else
                echo -e "  ${BLUE}ℹ${NC} No secrets found"
            fi
        else
            echo -e "  ${YELLOW}⚠${NC} Skipping (pass --secrets-source to scan a local repository or directory)"
        fi
    elif [ "$SKIP_SECRETS" = true ]; then
        echo -e "${YELLOW}[3.3]${NC} Local Secret Scanning"
        echo -e "  ${BLUE}ℹ${NC} SKIPPED (--no-secrets flag)"
    fi
    
    echo ""
fi

# ============================================================================
# PHASE 4: REPORTING
# ============================================================================

echo -e "${BLUE}[PHASE 4]${NC} Generating Report"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# Generate summary report
REPORT="$OUTPUT_DIR/REPORT.md"

cat > "$REPORT" << EOF
# Reconnaissance Report: ${TARGET}

**Date:** $(date)  
**Mode:** ${MODE}  
**Duration:** $(($(date +%s) - START_TIME)) seconds

---

## Scope Configuration

| Setting | Value |
|---------|-------|
| Subdomain Enum | $([ "$SKIP_SUBDOMAIN" = true ] && echo "Disabled" || echo "Enabled") |
| Cloud Discovery | $([ "$ENABLE_CLOUD" = true ] && echo "Enabled (opt-in)" || echo "Disabled") |
| Content Discovery | $([ "$SKIP_CONTENT" = true ] && echo "Disabled" || echo "Enabled") |
| Secret Scanning | $([ "$SKIP_SECRETS" = true ] && echo "Disabled" || echo "Enabled") |
| Custom Ports | $([ -n "$CUSTOM_PORTS" ] && echo "$CUSTOM_PORTS" || echo "Mode default") |
| Scope File | $([ -n "$SCOPE_FILE" ] && echo "$SCOPE_FILE" || echo "None") |
| Exclusion File | $([ -n "$EXCLUDE_FILE" ] && echo "$EXCLUDE_FILE" || echo "None") |

---

## Summary

| Metric | Count |
|--------|-------|
| Subdomains Discovered | ${SUBDOMAIN_COUNT} |
| Live Hosts | ${RESOLVED_COUNT} |
| Open Ports | ${PORT_COUNT} |
| HTTP Services | ${HTTP_COUNT} |
| Technologies Detected | ${TECH_COUNT:-0} |
$([ "$ENABLE_CLOUD" = true ] && echo "| Cloud Assets | ${CLOUD_COUNT:-0} |")

---

## Subdomain Enumeration

**Method:** $([ "$MODE" = "fast" ] && echo "Passive" || echo "Active")  
**Tool:** amass

\`\`\`
$(head -20 "$OUTPUT_DIR/subdomains/all-subdomains.txt" 2>/dev/null || echo "No subdomains found")
\`\`\`

$([ "${SUBDOMAIN_COUNT}" -gt 20 ] && echo "*(Showing first 20 of ${SUBDOMAIN_COUNT} total)*")

---

## Live HTTP Services

\`\`\`
$(head -20 "$OUTPUT_DIR/http/live-urls.txt" 2>/dev/null || echo "No HTTP services found")
\`\`\`

$([ "${HTTP_COUNT}" -gt 20 ] && echo "*(Showing first 20 of ${HTTP_COUNT} total)*")

---

## Technology Stack

$(jq -r '.matches[] | "- \(.app_name) (\(.version // "version unknown"))"' "$OUTPUT_DIR/tech/tech-stack.json" 2>/dev/null | sort -u | head -20 || echo "No technologies detected")

---

## Next Steps

1. **Manual Review:** Review HTTP services for interesting targets
2. **Screenshot:** Take screenshots of high-value targets
3. **Deep Dive:** Focus on specific services for vulnerability testing
4. **Content Discovery:** Run deeper content discovery on key targets
5. **Authentication:** Test for default credentials

---

## File Structure

\`\`\`
$(tree -L 2 "$OUTPUT_DIR" 2>/dev/null || find "$OUTPUT_DIR" -type f)
\`\`\`

---

**Report generated by:** Modern Recon Pipeline v2.1  
**Methodology:** TBHM v4 (Jason Haddix)  
**Scope Management:** Enabled
EOF

echo -e "${GREEN}✓${NC} Report generated: ${REPORT}"
echo ""

# ============================================================================
# COMPLETION
# ============================================================================

END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))
MINUTES=$((DURATION / 60))
SECONDS=$((DURATION % 60))

echo -e "${GREEN}[SUCCESS]${NC} Reconnaissance complete!"
echo -e "${GREEN}[*]${NC} Duration: ${MINUTES}m ${SECONDS}s"
echo -e "${GREEN}[*]${NC} Results: ${OUTPUT_DIR}"
echo -e "${GREEN}[*]${NC} Report: ${REPORT}"

# Scope summary
if [ -n "$SCOPE_FILE" ] || [ -n "$EXCLUDE_FILE" ]; then
    echo ""
    echo -e "${YELLOW}[SCOPE]${NC} Summary:"
    echo -e "  Total discovered: ${SUBDOMAIN_COUNT}"
    if [ -n "$SCOPE_FILE" ]; then
        echo -e "  In scope: ${INSCOPE_COUNT}"
    fi
    if [ -n "$EXCLUDE_FILE" ]; then
        echo -e "  Excluded: ${EXCLUDED_COUNT}"
    fi
fi

echo ""
echo -e "${BLUE}Next:${NC} Review ${REPORT} for findings"
