#!/bin/bash
# apply-dotfiles.sh - canonical NightForge dotfile deployment
# Usage: scripts/apply-dotfiles.sh [--dry-run] [--check] [--uninstall]

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOTFILES_DIR="$REPO_ROOT/dotfiles"
DRY_RUN=""
ACTION="stow"

for arg in "$@"; do
    case "$arg" in
        --dry-run) DRY_RUN="-n" ;;
        --check) ACTION="check" ;;
        --uninstall) ACTION="unstow" ;;
        -h|--help)
            echo "Usage: $0 [--dry-run] [--check] [--uninstall]"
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
    "ghostty"
    "gtk-3.0"
    "gtk-4.0"
    "hypr"
    "kitty"
    "nvim"
    "omarchy-user"
    "opencode"
    "operator-terminal"
    "qt6ct"
    "scripts"
    "ssh-agent"
    "starship"
    "systemd"
    "tmux"
    "tern"
    "zsh"
)

if ! command -v stow >/dev/null 2>&1; then
    echo "[-] GNU Stow is required: sudo pacman -S stow" >&2
    exit 1
fi

# Omarchy upgrades overwrite some stowed paths (hypr/*.lua, the omarchy menu
# extension) with plain files. GNU Stow correctly refuses to replace regular
# files, which would abort deployment mid-list. Reclaim those managed paths:
# move each colliding regular file into a timestamped backup before restowing.
# Only paths the package itself carries are touched — anything else in $HOME
# is left alone. Never use stow --adopt here: it would move the replacement
# files INTO the checkout and silently turn upstream defaults into ours.
# Stow runs with --no-folding so only leaf files are symlinks and every parent
# directory is real; with the default tree folding, whole directories become
# symlinks into the checkout and anything writing through them (Omarchy
# upgrades, app config writes) would write into the repo itself.
BACKUP_ROOT="${XDG_STATE_HOME:-$HOME/.local/state}/nightforge/backups"
BACKUP_DIR="$BACKUP_ROOT/$(date +%Y%m%d-%H%M%S)"

reclaim_collisions() {
    local pkg="$1"
    local backup_dir="$BACKUP_DIR"
    local src rel target
    while IFS= read -r -d '' src; do
        rel="${src#$pkg/}"
        target="$HOME/$rel"
        # Skip symlinks (stow owns and rewrites them) and anything absent.
        [[ -e "$target" && ! -L "$target" ]] || continue
        # Skip directories: stow shares real dirs with other packages.
        [[ -d "$target" ]] && continue
        if [[ -n "$DRY_RUN" ]]; then
            echo "[dry-run] would back up collision: $target"
        else
            mkdir -p "$backup_dir/$(dirname "$rel")"
            mv "$target" "$backup_dir/$rel"
            echo "[!] Backed up replaced config: $target -> $backup_dir/$rel"
        fi
    done < <(find "$pkg" -type f -print0)
}

check_drift() {
    local ok=0 unlinked=0 missing=0 drift=0
    local pkg src rel target resolved_src resolved_tgt
    cd "$DOTFILES_DIR"
    for pkg in "${PACKAGES[@]}"; do
        [[ -d "$pkg" ]] || continue
        while IFS= read -r -d '' src; do
            rel="${src#$pkg/}"
            target="$HOME/$rel"
            resolved_src="$(readlink -f "$DOTFILES_DIR/$src")"
            if [[ -L "$target" ]]; then
                resolved_tgt="$(readlink -f "$target" 2>/dev/null || true)"
                if [[ "$resolved_tgt" == "$resolved_src" ]]; then
                    ok=$((ok + 1))
                else
                    echo "[DRIFT]    $target (symlink -> $resolved_tgt, expected $resolved_src)"
                    drift=$((drift + 1))
                fi
            elif [[ ! -e "$target" ]]; then
                echo "[MISSING]  $target (package: $pkg)"
                missing=$((missing + 1))
            elif cmp -s "$resolved_src" "$target"; then
                echo "[UNLINKED] $target (identical regular file; package: $pkg)"
                unlinked=$((unlinked + 1))
            else
                echo "[DRIFT]    $target (differs from $pkg/$rel)"
                drift=$((drift + 1))
            fi
        done < <(find "$pkg" -type f -print0)
    done
    echo ""
    echo "Summary: stowed=$ok unlinked_identical=$unlinked missing=$missing drift=$drift"
    if [[ $drift -gt 0 || $missing -gt 0 ]]; then
        return 1
    fi
    return 0
}

if [[ "$ACTION" == "check" ]]; then
    check_drift
    exit $?
fi

cd "$DOTFILES_DIR"
for pkg in "${PACKAGES[@]}"; do
    if [[ ! -d "$pkg" ]]; then
        echo "[!] Skipping missing dotfiles package: $pkg" >&2
        continue
    fi
    echo "[*] $ACTION $pkg"
    if [[ "$ACTION" == "unstow" ]]; then
        stow -v --no-folding $DRY_RUN -t "$HOME" -D "$pkg" || true
    else
        reclaim_collisions "$pkg"
        stow -v -R --no-folding $DRY_RUN -t "$HOME" "$pkg"
    fi
done

echo "[+] Dotfiles $ACTION complete."
