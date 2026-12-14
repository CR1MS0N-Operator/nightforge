#!/bin/bash
# apply-dotfiles.sh - canonical NightForge dotfile deployment
# Usage: scripts/apply-dotfiles.sh [--dry-run] [--uninstall]

set -euo pipefail
umask 077

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
DOTFILES_DIR="$REPO_ROOT/dotfiles"
DRY_RUN=""
ACTION="stow"

for arg in "$@"; do
    case "$arg" in
        --dry-run) DRY_RUN="-n" ;;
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

if [[ -z "$DRY_RUN" ]]; then
    mkdir -p -- "$BACKUP_ROOT"
    chmod 700 "$BACKUP_ROOT"
fi

reclaim_collisions() {
    local pkg="$1"
    local backup_dir="$BACKUP_DIR"
    local src rel target
    while IFS= read -r -d '' src; do
        rel="${src#$pkg/}"
        target="$HOME/$rel"
        # Skip symlinks (stow owns and rewrites them) and anything absent.
        [[ -e "$target" && ! -L "$target" ]] || continue
        # Skip content stow already owns through a symlinked parent directory
        # (a tree-folded deployment): the path then resolves inside this
        # checkout, so the "collision" is our own file — backing it up would
        # move it out of the repo. Restow rebuilds the structure on its own.
        local resolved
        resolved="$(readlink -f "$target")"
        case "$resolved" in
            "$DOTFILES_DIR"/*) continue ;;
        esac
        # Skip directories: stow shares real dirs with other packages.
        [[ -d "$target" ]] && continue
        if [[ -n "$DRY_RUN" ]]; then
            echo "[dry-run] would back up collision: $target"
        else
            mkdir -p -- "$backup_dir/$(dirname -- "$rel")"
            mv -- "$target" "$backup_dir/$rel"
            echo "$target" >> "$backup_dir/MANIFEST"
            echo "[!] Backed up replaced config: $target -> $backup_dir/$rel"
        fi
    done < <(find "$pkg" -type f -print0)
}

# Restore the files deployment displaced, after unstowing. Newest backup
# first, one restore per path, and only where the path is still vacant —
# anything the operator or Omarchy has since written stays put.
restore_originals() {
    [[ -d "$BACKUP_ROOT" ]] || return 0
    local dir manifest target stored
    local -A restored=()
    while IFS= read -r dir; do
        manifest="$BACKUP_ROOT/$dir/MANIFEST"
        [[ -f "$manifest" ]] || continue
        while IFS= read -r target; do
            [[ -n "$target" ]] || continue
            [[ -z "${restored[$target]:-}" ]] || continue
            # Restore only canonical paths inside this user's HOME. A damaged
            # or hostile manifest must not turn uninstall into arbitrary writes.
            local canonical_home canonical_target
            canonical_home="$(realpath -m -- "$HOME")"
            canonical_target="$(realpath -m -- "$target")"
            case "$canonical_target" in
                "$canonical_home"/*) target="$canonical_target" ;;
                *) continue ;;
            esac
            stored="$BACKUP_ROOT/$dir/${target#"$canonical_home"/}"
            if [[ ! -e "$target" && -f "$stored" ]]; then
                if [[ -n "$DRY_RUN" ]]; then
                    echo "[dry-run] would restore original: $target"
                else
                    mkdir -p -- "$(dirname -- "$target")"
                    mv -- "$stored" "$target"
                    echo "[+] Restored original: $target"
                fi
                restored[$target]=1
            fi
        done < "$manifest"
    done < <(ls -1 "$BACKUP_ROOT" 2>/dev/null | sort -r)
}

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

if [[ "$ACTION" == "unstow" ]]; then
    restore_originals
elif [[ -z "$DRY_RUN" && "${NIGHTFORGE_SKIP_TMUX_PLUGINS:-0}" != "1" ]]; then
    "$REPO_ROOT/scripts/setup/install-tmux-plugins.sh"
fi

echo "[+] Dotfiles $ACTION complete."
