#!/bin/bash
# Container Management Script - Enhanced
# Uses host network for builds (speed), bridge network for runtime (security)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
WORK_DIR="${WORK_DIR:-$PWD}"
EXPORT_DIR="${EXPORT_DIR:-$PWD}"

VERSION="0.1.0"
PROFILES=(toolbox web re ad)

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

usage() {
    cat << EOF
Usage: $(basename "$0") <command> <profile> [options]

Commands:
    build <profile>    Build container (uses host network for speed)
    build-all          Build toolbox first, then all profiles
    run <profile>      Run container (uses bridge network for security)
    export <profile>   Save image to a tar for air-gapped transfer
    import <tar>       Load an exported image tar
    list               List all built images
    clean              Remove old/dangling images

Profiles:
    toolbox    Base container with core utilities
    web        Web reconnaissance and OSINT
    re         Reverse engineering and exploit development
    ad         Active Directory assessment

Examples:
    $(basename "$0") build-all
    $(basename "$0") build web
    $(basename "$0") run web
    $(basename "$0") export ad
    $(basename "$0") import offsec-ad-${VERSION}-$(date +%Y%m%d).tar
    $(basename "$0") list
EOF
    exit 1
}

check_engagement_dir() {
    [[ "$PWD" =~ /engage/[^/]+$ ]] || [[ -d "c2" ]] || [[ -d "recon" ]] || [[ -d "exploit" ]]
}

warn_not_in_engagement() {
    echo -e "${YELLOW}⚠️  Warning: Not in an engagement directory${NC}"
    echo -e "${BLUE}Current:${NC} $PWD"
    echo -e "${YELLOW}Will mount:${NC} $PWD → /work"
    echo ""
    echo -e "${BLUE}Recommended:${NC}"
    echo "  1. cd ~/engage/<engagement-name>"
    echo "  2. chmod 777 ."
    echo ""
    read -p "Continue? (y/N) " -n 1 -r
    echo
    [[ $REPLY =~ ^[Yy]$ ]] || exit 0
}

build() {
    local PROFILE="$1"
    local IMAGE="localhost/offsec-${PROFILE}:${VERSION}"
    local DATE_TAG
    DATE_TAG="localhost/offsec-${PROFILE}:$(date +%Y%m%d)"
    local CONTAINERFILE="$REPO_ROOT/modules/container/${PROFILE}/Containerfile"

    [[ -f "$CONTAINERFILE" ]] || {
        echo -e "${RED}[ERROR]${NC} Containerfile not found: $CONTAINERFILE"
        return 1
    }

    echo -e "${BLUE}[*]${NC} Building ${PROFILE} (${IMAGE})..."
    echo -e "${BLUE}[*]${NC} Using host network for speed..."

    # Derived profiles take their base image from the Containerfile ARG so a
    # VERSION bump rebuilds them against the new toolbox, not a stale one.
    local BUILD_ARGS=()
    if [[ "$PROFILE" != "toolbox" ]]; then
        BUILD_ARGS+=(--build-arg "TOOLBOX_IMAGE=containers-storage:localhost/offsec-toolbox:${VERSION}")
    fi

    if podman build \
        --network=host \
        "${BUILD_ARGS[@]}" \
        -f "$CONTAINERFILE" \
        -t "$IMAGE" \
        -t "$DATE_TAG" \
        "$REPO_ROOT"; then
        echo -e "${GREEN}[✓]${NC} Built: ${IMAGE}"
        echo -e "${GREEN}[✓]${NC} Tagged: ${DATE_TAG}"
    else
        echo -e "${RED}[ERROR]${NC} Build failed"
        return 1
    fi
}

run() {
    local PROFILE="$1"
    local IMAGE="localhost/offsec-${PROFILE}:${VERSION}"

    podman image exists "$IMAGE" || {
        echo -e "${RED}[ERROR]${NC} Image not found: $IMAGE"
        echo "Build it: $0 build $PROFILE"
        exit 1
    }

    check_engagement_dir || warn_not_in_engagement

    echo -e "${BLUE}[*]${NC} Running ${PROFILE}..."
    echo -e "${BLUE}[*]${NC} Mount: $WORK_DIR → /work"
    echo -e "${BLUE}[*]${NC} Network: bridge (isolated)"

    podman run -it --rm \
        -v "$WORK_DIR:/work:z" \
        -w /work \
        --cap-add=NET_RAW \
        --cap-add=NET_ADMIN \
        --hostname "offsec-${PROFILE}" \
        "$IMAGE" \
        bash -l
}

build_all() {
    local FAILED=()
    local SKIP_REST=0
    for PROFILE in "${PROFILES[@]}"; do
        # Derived profiles build FROM toolbox; without it they would either
        # fail anyway or silently inherit a stale base image.
        if [[ $SKIP_REST -eq 1 ]]; then
            echo -e "${YELLOW}[!]${NC} Skipping ${PROFILE} (toolbox build failed)"
            FAILED+=("$PROFILE")
            continue
        fi

        echo -e "${BLUE}[*]${NC} Building profile: ${PROFILE}"
        if ! build "$PROFILE"; then
            FAILED+=("$PROFILE")
            if [[ "$PROFILE" == "toolbox" ]]; then
                SKIP_REST=1
            fi
        fi
        echo ""
    done

    if [[ ${#FAILED[@]} -gt 0 ]]; then
        echo -e "${RED}[ERROR]${NC} Failed profiles: ${FAILED[*]}"
        exit 1
    fi
    echo -e "${GREEN}[✓]${NC} All profiles built"
}

export_image() {
    local PROFILE="$1"
    local IMAGE="localhost/offsec-${PROFILE}:${VERSION}"
    local OUT
    OUT="${EXPORT_DIR}/offsec-${PROFILE}-${VERSION}-$(date +%Y%m%d).tar"

    podman image exists "$IMAGE" || {
        echo -e "${RED}[ERROR]${NC} Image not found: $IMAGE"
        echo "Build it first: $0 build $PROFILE"
        exit 1
    }

    mkdir -p "$EXPORT_DIR"
    echo -e "${BLUE}[*]${NC} Exporting ${IMAGE} → ${OUT}"

    # Export every tag that actually points at this image (version + the
    # build-day snapshot), so a later-day export keeps the right date tag.
    local SAVE_TAGS=()
    while IFS= read -r TAG; do
        if [[ "$TAG" == "localhost/offsec-${PROFILE}:"* ]]; then
            SAVE_TAGS+=("$TAG")
        fi
    done < <(podman image inspect "$IMAGE" --format '{{range .RepoTags}}{{println .}}{{end}}')
    if [[ ${#SAVE_TAGS[@]} -eq 0 ]]; then
        SAVE_TAGS=("$IMAGE")
    fi

    # Write to a temp file and move into place: podman save refuses to
    # overwrite an existing archive, and a failed save must not clobber one.
    local TMP_OUT="${OUT}.tmp.$$"
    if podman save --format docker-archive -o "$TMP_OUT" "${SAVE_TAGS[@]}"; then
        mv -f "$TMP_OUT" "$OUT"
        echo -e "${GREEN}[✓]${NC} Exported: ${OUT}"
        echo -e "${BLUE}[*]${NC} Import on target: $0 import ${OUT}"
    else
        rm -f "$TMP_OUT"
        echo -e "${RED}[ERROR]${NC} Export failed"
        exit 1
    fi
}

import_image() {
    local TAR="$1"
    [[ -f "$TAR" ]] || {
        echo -e "${RED}[ERROR]${NC} Archive not found: $TAR"
        exit 1
    }

    echo -e "${BLUE}[*]${NC} Importing ${TAR}..."
    if podman load -i "$TAR"; then
        echo -e "${GREEN}[✓]${NC} Import complete"
        list || true
    else
        echo -e "${RED}[ERROR]${NC} Import failed"
        exit 1
    fi
}

list() {
    echo -e "${BLUE}[*]${NC} Container images:"
    podman images | grep -E "offsec-(toolbox|web|re|ad)" | sort
}

clean() {
    echo -e "${YELLOW}[*]${NC} Cleaning..."
    podman image prune -f
    echo -e "${GREEN}[✓]${NC} Done"
}

# Main
case "${1:-}" in
    build) build "${2:-}" ;;
    build-all) build_all ;;
    run) run "${2:-}" ;;
    export) export_image "${2:-}" ;;
    import) import_image "${2:-}" ;;
    list) list ;;
    clean) clean ;;
    *) usage ;;
esac
