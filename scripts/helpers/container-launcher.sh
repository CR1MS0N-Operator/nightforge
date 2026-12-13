#!/bin/bash
# Container Launcher - Interactive Menu with Engagement Selection

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$SCRIPT_DIR/../.." && pwd)"
CONTAINER_SCRIPT="$REPO_ROOT/modules/container/scripts/container.sh"

# First, select container
CONTAINER=$(cat << 'EOF' | fuzzel --dmenu --prompt "Container:" --width 60
🌐 Web (Recon & OSINT)
🔍 RE (Reverse Engineering)
🏢 AD (Active Directory)
🛠️  Toolbox (Base Utilities)
EOF
)

[ -z "$CONTAINER" ] && exit 0

# If Web/AD selected, prompt for engagement directory
if [[ "$CONTAINER" =~ "Web" ]] || [[ "$CONTAINER" =~ "AD" ]]; then
    # Get list of engagement directories
    ENGAGEMENTS=$(find "$HOME/engage" -maxdepth 1 -mindepth 1 -type d -printf "%f\n" | sort)
    
    if [ -z "$ENGAGEMENTS" ]; then
        # No engagements, just use ~/engage
        ENGAGEMENT_DIR="$HOME/engage"
    else
        # Let user pick engagement
        SELECTED=$(echo "$ENGAGEMENTS" | fuzzel --dmenu --prompt "Engagement:" --width 60)
        
        if [ -z "$SELECTED" ]; then
            exit 0
        fi
        
        ENGAGEMENT_DIR="$HOME/engage/$SELECTED"
    fi
else
    # For RE/Toolbox, use current directory or home
    ENGAGEMENT_DIR="$PWD"
fi

# Launch container in selected directory. The command string is fixed and all
# operator-controlled values arrive as positional parameters, so paths with
# quotes or whitespace cannot become shell syntax.
case "$CONTAINER" in
    *"Web"*)
        profile=web
        ;;
    *"RE"*)
        profile=re
        ;;
    *"AD"*)
        profile=ad
        ;;
    *"Toolbox"*)
        profile=toolbox
        ;;
    *)
        exit 0
        ;;
esac

ghostty -e bash -c 'cd -- "$1" && "$2" run "$3"; exec bash' bash \
    "$ENGAGEMENT_DIR" "$CONTAINER_SCRIPT" "$profile"
