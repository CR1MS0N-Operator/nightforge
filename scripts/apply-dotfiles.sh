#!/bin/bash
# apply-dotfiles.sh - canonical NightForge dotfile deployment
# Usage: scripts/apply-dotfiles.sh [--dry-run] [--uninstall]

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOTFILES_DIR="$REPO_ROOT/dotfiles"
DRY_RUN=""
ACTION="stow"

for arg in "$@"; do
    case "$arg" in
        --dry-run) DRY_RUN="--dry-run" ;;
        --uninstall) ACTION="unstow" ;;
        -h|--help)
            echo "Usage: $0 [--dry-run] [--uninstall]"
            exit 0
            ;;
        *)
            echo "Unknown option: $arg" >&2
            exit 1
            ;;
    esac
done

# Explicit package list keeps deployment reproducible and avoids stowing
# non-dotfile directories. Package names are directories under dotfiles/.
PACKAGES=(
    "btop"
    "fish"
    "fontconfig"
    "fuzzel"
    "ghostty"
    "gtk-3.0"
    "gtk-4.0"
    "gtklock"
    "hypr"
    "kitty"
    "mako"
    "nvim"
    "omarchy-user"
    "opencode"
    "operator-terminal"
    "qt6ct"
    "rofi"
    "satty"
    "scripts"
    "ssh-agent"
    "starship"
    "swaylock"
    "swayosd"
    "systemd"
    "tmux"
    "zsh"
)

if ! command -v stow >/dev/null 2>&1; then
    echo "[-] GNU Stow is required: sudo pacman -S stow" >&2
    exit 1
fi

cd "$DOTFILES_DIR"
for pkg in "${PACKAGES[@]}"; do
    if [[ ! -d "$pkg" ]]; then
        echo "[!] Skipping missing dotfiles package: $pkg" >&2
        continue
    fi
    echo "[*] $ACTION $pkg"
    if [[ "$ACTION" == "unstow" ]]; then
        stow -v $DRY_RUN -t "$HOME" -D "$pkg" || true
    else
        stow -v -R $DRY_RUN -t "$HOME" "$pkg"
    fi
done

echo "[+] Dotfiles $ACTION complete."
