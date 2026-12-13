#!/usr/bin/env bash
set -euo pipefail
umask 077

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
cd "$REPO_ROOT"

usage() {
  cat <<'USAGE'
  ./install.sh --profile local-only|solo-operator|team-operator [--with-container] [--yes] [--dry-run]

Options:
  --with-container  Install rootless Podman toolchain (optional module)
  --yes             Unattended install (passes --noconfirm to pacman)
  --dry-run         Print what would be installed; do not change the system

Notes:
- Installs pacman packages defined in profiles/*.profile (which reference manifests/*.pacman.txt)
- Links NIGHTFORGE_ROOT (default ~/.local/share/nightforge) to this repo for user commands
- Does NOT apply dotfiles. Use scripts/apply-dotfiles.sh for that.
USAGE
}

PROFILE=""
YES=0
WITH_CONTAINER=0
DRY_RUN=0
NIGHTFORGE_ROOT="${NIGHTFORGE_ROOT:-$HOME/.local/share/nightforge}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --profile) PROFILE="${2:-}"; shift 2 ;;
    --yes) YES=1; shift ;;
    --with-container) WITH_CONTAINER=1; shift ;;
    --dry-run) DRY_RUN=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "Unknown arg: $1"; usage; exit 1 ;;
  esac
done

[[ -n "$PROFILE" ]] || { echo "Missing --profile"; usage; exit 1; }
case "$PROFILE" in
  local-only|solo-operator|team-operator) ;;
  *) echo "Invalid profile: $PROFILE" >&2; exit 2 ;;
esac

PROFILE_FILE="profiles/${PROFILE}.profile"
[[ -f "$PROFILE_FILE" ]] || { echo "Profile not found: $PROFILE_FILE"; exit 1; }

PACMAN_INSTALL_ARGS=(--needed)
if [[ "$YES" -eq 1 ]]; then
  PACMAN_INSTALL_ARGS+=(--noconfirm)
fi

echo "[*] Profile: $PROFILE"
echo "[*] Profile file: $PROFILE_FILE"
echo "[*] Container module: $([[ "$WITH_CONTAINER" -eq 1 ]] && echo ENABLED || echo disabled)"
echo "[*] Mode: $([[ "$DRY_RUN" -eq 1 ]] && echo DRY-RUN || echo APPLY)"
echo "[*] NightForge root link: $NIGHTFORGE_ROOT"
echo "[*] pacman install args: ${PACMAN_INSTALL_ARGS[*]}"

# Gather manifests listed in the profile (+ optional container manifest)
MANIFESTS=()
while IFS= read -r manifest; do
  [[ -z "$manifest" ]] && continue
  MANIFESTS+=("$manifest")
done < "$PROFILE_FILE"

if [[ "$WITH_CONTAINER" -eq 1 ]]; then
  MANIFESTS+=("manifests/container.pacman.txt")
fi

PKGS=()
for manifest in "${MANIFESTS[@]}"; do
  if [[ ! "$manifest" =~ ^manifests/[A-Za-z0-9._-]+\.pacman\.txt$ ]]; then
    echo "Invalid manifest path in $PROFILE_FILE: $manifest" >&2
    exit 1
  fi
  [[ -f "$manifest" ]] || { echo "Missing manifest: $manifest"; exit 1; }

  echo "[*] Reading manifest: $manifest"
  while IFS= read -r line; do
    [[ -z "$line" ]] && continue
    [[ "$line" =~ ^[[:space:]]*# ]] && continue
    if [[ ! "$line" =~ ^[A-Za-z0-9@._+][A-Za-z0-9@._+-]*$ ]]; then
      echo "Invalid package name in $manifest: $line" >&2
      exit 1
    fi
    PKGS+=("$line")
  done < "$manifest"
done

declare -A SEEN_PKGS=()
UNIQUE_PKGS=()
for pkg in ${PKGS[@]+"${PKGS[@]}"}; do
  if [[ -z "${SEEN_PKGS[$pkg]:-}" ]]; then
    SEEN_PKGS[$pkg]=1
    UNIQUE_PKGS+=("$pkg")
  fi
done
PKGS=("${UNIQUE_PKGS[@]}")

echo
echo "[*] Packages to install (${#PKGS[@]}):"
if [[ "${#PKGS[@]}" -gt 0 ]]; then
  printf '  - %s\n' "${PKGS[@]}"
else
  echo "  (none)"
fi
echo

echo "[*] Standard directories to ensure:"
echo "  - $HOME/engage"
echo "  - $HOME/loot (chmod 700)"
echo "  - $HOME/notes"
echo "  - $HOME/exploitdev"
echo "  - $HOME/projects"
echo "  - $NIGHTFORGE_ROOT -> $REPO_ROOT"
echo

if [[ "$DRY_RUN" -eq 1 ]]; then
  echo "[*] Dry run complete. No changes made."
  exit 0
fi

echo "[*] Updating package DB + upgrading system..."
if [[ "$YES" -eq 1 ]]; then
  sudo pacman -Syu --noconfirm
else
  sudo pacman -Syu
fi

echo "[*] Installing packages..."
if [[ "${#PKGS[@]}" -gt 0 ]]; then
  sudo pacman -S "${PACMAN_INSTALL_ARGS[@]}" "${PKGS[@]}"
fi

mkdir -p "$HOME/engage" "$HOME/loot" "$HOME/notes" "$HOME/exploitdev" "$HOME/projects"
chmod 700 "$HOME/engage" "$HOME/loot" "$HOME/notes" "$HOME/exploitdev"

# Enable the repository-managed security and Beads hooks for this checkout.
# Git cannot safely activate hooks from a fresh clone by itself; installation
# is the operator's explicit trust boundary. Preserve an existing hooks path.
if [[ -d "$REPO_ROOT/.beads/hooks" ]]; then
  existing_hooks_path="$(git -C "$REPO_ROOT" config --local --get core.hooksPath 2>/dev/null || true)"
  if [[ -z "$existing_hooks_path" ]]; then
    git -C "$REPO_ROOT" config core.hooksPath .beads/hooks
    echo "[*] Enabled repository git hooks: .beads/hooks"
  elif [[ "$existing_hooks_path" != ".beads/hooks" ]]; then
    echo "[!] core.hooksPath is already $existing_hooks_path; leaving it unchanged" >&2
  fi
fi

if [[ -L "$NIGHTFORGE_ROOT" || ! -e "$NIGHTFORGE_ROOT" ]]; then
  mkdir -p "$(dirname "$NIGHTFORGE_ROOT")"
  ln -sfn "$REPO_ROOT" "$NIGHTFORGE_ROOT"
  echo "[*] Linked NightForge root: $NIGHTFORGE_ROOT -> $REPO_ROOT"
elif [[ ! -x "$NIGHTFORGE_ROOT/scripts/engagement/init-engagement.sh" ]]; then
  echo "Cannot link NightForge root: $NIGHTFORGE_ROOT exists and is not a NightForge checkout" >&2
  exit 1
fi

echo
echo "[*] Installation complete."
echo "[*] Next steps:"
printf '    1) %q\n' "$REPO_ROOT/scripts/apply-dotfiles.sh"
printf '    2) %q <name> [target]\n' "$NIGHTFORGE_ROOT/scripts/engagement/init-engagement.sh"
printf '    3) %q <name>\n' "$NIGHTFORGE_ROOT/scripts/tmux-engage.sh"

