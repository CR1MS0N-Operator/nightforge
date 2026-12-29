#!/bin/bash
# Merge rendered Omarchy palette seeds into Antigravity's real config files
# without clobbering unrelated settings or widening file permissions.
#
# Antigravity is a standalone Electron app (not a VS Code fork):
#   - ~/.gemini/config/config.json (mode 0600) stores userSettings.themeMode
#     and customThemeSeedsDark/customThemeSeedsLight.
#   - ~/.config/Antigravity/app_storage.json stores hubSurfaceBackgroundColor
#     for the initial window/curtain background.

set -euo pipefail

dest="${THEME_ADAPTER_DEST:-${2:-}}"
if [[ -z "$dest" || ! -f "$dest" ]]; then
  echo "antigravity post-apply: missing rendered theme file" >&2
  exit 1
fi
if ! command -v jq >/dev/null 2>&1; then
  echo "antigravity post-apply: jq is required" >&2
  exit 1
fi

jq -e 'type == "object"' "$dest" >/dev/null
mode="$(jq -r '.mode // "dark"' "$dest")"
bg="$(jq -r '.background // empty' "$dest")"
fg="$(jq -r '.foreground // empty' "$dest")"
accent="$(jq -r '.accent // empty' "$dest")"

for hex in "$bg" "$fg" "$accent"; do
  if [[ ! "$hex" =~ ^#[0-9A-Fa-f]{6}$ ]]; then
    echo "antigravity post-apply: invalid hex color: $hex" >&2
    exit 1
  fi
done

if [[ "$mode" == "light" ]]; then
  theme_mode="THEME_MODE_LIGHT"
  seeds_key="customThemeSeedsLight"
else
  theme_mode="THEME_MODE_DARK"
  seeds_key="customThemeSeedsDark"
fi

config_file="$HOME/.gemini/config/config.json"
storage_file="$HOME/.config/Antigravity/app_storage.json"

# Validate every existing target before writing any file.
for target in "$config_file" "$storage_file"; do
  if [[ -f "$target" ]]; then
    if ! jq -e 'type == "object"' "$target" >/dev/null 2>&1; then
      echo "antigravity post-apply: invalid JSON object in $target" >&2
      exit 1
    fi
  fi
done

merge_json_atomic() {
  local target="$1"
  local default_perm="$2"
  shift 2

  local resolved dir perm tmp
  resolved="$(readlink -f "$target")"
  dir="$(dirname "$resolved")"
  perm="$(stat -c '%a' "$resolved" 2>/dev/null || printf '%s' "$default_perm")"
  # mktemp creates mode 0600 so private files like config.json stay private.
  tmp="$(mktemp "$dir/.omarchy-antigravity.XXXXXX")"
  if ! jq "$@" "$resolved" >"$tmp"; then
    rm -f "$tmp"
    echo "antigravity post-apply: failed to update $target" >&2
    exit 1
  fi
  chmod "$perm" "$tmp"
  if cmp -s "$resolved" "$tmp"; then
    rm -f "$tmp"
    return 0
  fi
  mv "$tmp" "$resolved"
}

if [[ -f "$config_file" ]]; then
  # shellcheck disable=SC2016
  merge_json_atomic "$config_file" "600" \
    --arg theme_mode "$theme_mode" \
    --arg seeds_key "$seeds_key" \
    --arg bg "$bg" \
    --arg fg "$fg" \
    --arg accent "$accent" \
    '.userSettings = ((.userSettings // {}) + {
      themeMode: $theme_mode,
      ($seeds_key): {
        background: $bg,
        foregroundOverride: $fg,
        primary: $accent
      }
    })'
fi

if [[ -f "$storage_file" ]]; then
  # shellcheck disable=SC2016
  merge_json_atomic "$storage_file" "644" \
    --arg bg "$bg" \
    '.hubSurfaceBackgroundColor = $bg'
fi
