#!/bin/bash
# wallpaper-rotate.sh - rotate the Omarchy background without repeating the current image.
# Usage: wallpaper-rotate.sh

set -euo pipefail

WALLPAPER_DIR="${NIGHTFORGE_WALLPAPER_DIR:-$HOME/Pictures/wallpapers}"
CACHE_FILE="${NIGHTFORGE_CURRENT_WALLPAPER_CACHE:-$HOME/.cache/current_wallpaper}"

log_info()  { echo "[+] $*"; }
log_error() { echo "[-] $*"; }

if [[ ! -d "$WALLPAPER_DIR" ]]; then
    log_error "wallpaper directory not found: $WALLPAPER_DIR"
    exit 1
fi

mapfile -t wallpapers < <(find "$WALLPAPER_DIR" -type f \( -iname "*.jpg" -o -iname "*.jpeg" -o -iname "*.png" -o -iname "*.webp" \) | sort)
if (( ${#wallpapers[@]} == 0 )); then
    log_error "no wallpapers found in $WALLPAPER_DIR"
    exit 1
fi

CURRENT=""
[[ -f "$CACHE_FILE" ]] && CURRENT="$(cat "$CACHE_FILE")"

# Pick from anything except the current image; with a one-image library
# there is nothing to rotate to, so exit success without changing anything.
candidates=()
for wp in "${wallpapers[@]}"; do
    [[ "$wp" == "$CURRENT" ]] || candidates+=("$wp")
done
if [[ ${#candidates[@]} -eq 0 ]]; then
    echo "wallpaper-rotate: only the current image available, nothing to do"
    exit 0
fi
NEW_WALLPAPER="${candidates[RANDOM % ${#candidates[@]}]}"

mkdir -p "$(dirname "$CACHE_FILE")"
printf '%s
' "$NEW_WALLPAPER" > "$CACHE_FILE"

if command -v omarchy-theme-bg-set >/dev/null 2>&1; then
    omarchy-theme-bg-set "$NEW_WALLPAPER"
elif command -v awww >/dev/null 2>&1; then
    awww img "$NEW_WALLPAPER" --transition-type wipe --transition-duration 1
elif command -v swww >/dev/null 2>&1; then
    swww img "$NEW_WALLPAPER" --transition-type wipe --transition-duration 1
else
    log_error "no wallpaper setter found (omarchy, awww, or swww)"
    exit 1
fi

log_info "wallpaper changed to: $(basename "$NEW_WALLPAPER")"
