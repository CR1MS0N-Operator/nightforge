#!/bin/bash
# Install Omarchy's generated VS Code color theme into Devin Desktop (a VS Code
# fork missed by omarchy-theme-set-vscode) without overwriting unrelated
# extensions or JSONC comments in User/settings.json.

set -euo pipefail

if ! command -v jq >/dev/null 2>&1; then
  echo "devin post-apply: jq is required" >&2
  exit 1
fi

generated_theme="$HOME/.local/state/omarchy/current/theme/vscode-theme.json"
if [[ ! -f "$generated_theme" ]]; then
  echo "devin post-apply: skipping (missing $generated_theme)" >&2
  exit 0
fi

if ! jq -e 'type == "object"' "$generated_theme" >/dev/null 2>&1; then
  echo "devin post-apply: invalid JSON object in $generated_theme" >&2
  exit 1
fi

ext_name="omarchy-theme"
ext_id="local.$ext_name"
ext_base="$HOME/.devin/extensions"
ext_dir="$ext_base/$ext_name"
extensions_file="$ext_base/extensions.json"
obsolete_file="$ext_base/.obsolete"
user_dir="$HOME/.config/Devin/User"
settings_path="$user_dir/settings.json"

# Validate existing files before mutating anything.
if [[ -f "$extensions_file" ]]; then
  if ! jq -e 'type == "array"' "$extensions_file" >/dev/null 2>&1; then
    echo "devin post-apply: invalid JSON array in $extensions_file" >&2
    exit 1
  fi
fi
if [[ -f "$obsolete_file" ]]; then
  if ! jq -e 'type == "object"' "$obsolete_file" >/dev/null 2>&1; then
    echo "devin post-apply: invalid JSON object in $obsolete_file" >&2
    exit 1
  fi
fi
if [[ -f "$settings_path" ]]; then
  resolved_settings="$(readlink -f "$settings_path")"
  if ! grep -q '{' "$resolved_settings" || ! grep -q '}' "$resolved_settings"; then
    echo "devin post-apply: malformed settings file $settings_path" >&2
    exit 1
  fi
fi

theme_type="$(jq -r '.type // "dark"' "$generated_theme")"
if [[ "$theme_type" == "light" ]]; then
  ui_theme="vs"
else
  ui_theme="vs-dark"
fi

# Match omarchy-theme-set-vscode: derive version from theme bytes so VS Code
# keeps its cache for identical palettes and invalidates it on palette changes.
ext_version="1.0.$(cksum "$generated_theme" | cut -d' ' -f1)"

write_atomic() {
  local target="$1"
  local perm="$2"
  local src="$3"
  local dir tmp
  dir="$(dirname "$target")"
  tmp="$(mktemp "$dir/.omarchy-devin.XXXXXX")"
  if ! cp "$src" "$tmp"; then
    rm -f "$tmp"
    exit 1
  fi
  chmod "$perm" "$tmp"
  if [[ -f "$target" ]] && cmp -s "$target" "$tmp"; then
    rm -f "$tmp"
    return 0
  fi
  mv "$tmp" "$target"
}

mkdir -p "$ext_dir/themes"
write_atomic "$ext_dir/themes/omarchy-color-theme.json" 644 "$generated_theme"

pkg_tmp="$(mktemp "$ext_dir/.omarchy-pkg.XXXXXX")"
cat >"$pkg_tmp" <<EOF
{
  "name": "$ext_name",
  "displayName": "Omarchy",
  "description": "Omarchy color theme",
  "publisher": "local",
  "version": "$ext_version",
  "engines": { "vscode": "^1.70.0" },
  "categories": ["Themes"],
  "contributes": {
    "themes": [{
      "label": "Omarchy",
      "uiTheme": "$ui_theme",
      "path": "./themes/omarchy-color-theme.json",
      "_watch": true
    }]
  }
}
EOF
chmod 644 "$pkg_tmp"
if [[ -f "$ext_dir/package.json" ]] && cmp -s "$ext_dir/package.json" "$pkg_tmp"; then
  rm -f "$pkg_tmp"
else
  mv "$pkg_tmp" "$ext_dir/package.json"
fi

if [[ -f "$obsolete_file" ]]; then
  obs_tmp="$(mktemp "$ext_base/.omarchy-obsolete.XXXXXX")"
  obs_perm="$(stat -c '%a' "$obsolete_file" 2>/dev/null || printf '644')"
  if ! jq --arg prefix "$ext_id-" 'with_entries(select(.key | startswith($prefix) | not))' "$obsolete_file" >"$obs_tmp"; then
    rm -f "$obs_tmp"
    echo "devin post-apply: failed to update $obsolete_file" >&2
    exit 1
  fi
  if [[ "$(jq 'length' "$obs_tmp")" == "0" ]]; then
    rm -f "$obs_tmp" "$obsolete_file"
  else
    chmod "$obs_perm" "$obs_tmp"
    if cmp -s "$obsolete_file" "$obs_tmp"; then
      rm -f "$obs_tmp"
    else
      mv "$obs_tmp" "$obsolete_file"
    fi
  fi
fi

ext_perm="644"
if [[ -f "$extensions_file" ]]; then
  ext_perm="$(stat -c '%a' "$extensions_file" 2>/dev/null || printf '644')"
fi
ext_tmp="$(mktemp "$ext_base/.omarchy-extensions.XXXXXX")"
if [[ -f "$extensions_file" ]]; then
  jq \
    --arg id "$ext_id" \
    --arg version "$ext_version" \
    --arg fs_path "$ext_dir" \
    --arg external "file://$ext_dir" \
    --arg relative "$ext_name" \
    'map(select(.identifier.id != $id)) + [{
      identifier: { id: $id },
      version: $version,
      location: {
        "$mid": 1,
        fsPath: $fs_path,
        external: $external,
        path: $fs_path,
        scheme: "file"
      },
      relativeLocation: $relative
    }]' \
    "$extensions_file" >"$ext_tmp" || { rm -f "$ext_tmp"; exit 1; }
else
  jq -n \
    --arg id "$ext_id" \
    --arg version "$ext_version" \
    --arg fs_path "$ext_dir" \
    --arg external "file://$ext_dir" \
    --arg relative "$ext_name" \
    '[{
      identifier: { id: $id },
      version: $version,
      location: {
        "$mid": 1,
        fsPath: $fs_path,
        external: $external,
        path: $fs_path,
        scheme: "file"
      },
      relativeLocation: $relative
    }]' >"$ext_tmp" || { rm -f "$ext_tmp"; exit 1; }
fi
chmod "$ext_perm" "$ext_tmp"
if [[ -f "$extensions_file" ]] && cmp -s "$extensions_file" "$ext_tmp"; then
  rm -f "$ext_tmp"
else
  mv "$ext_tmp" "$extensions_file"
fi

if [[ -d "$user_dir" ]]; then
  if [[ ! -f "$settings_path" ]]; then
    s_tmp="$(mktemp "$user_dir/.omarchy-settings.XXXXXX")"
    printf '{\n  "workbench.colorTheme": "Omarchy"\n}\n' >"$s_tmp"
    chmod 644 "$s_tmp"
    mv "$s_tmp" "$settings_path"
  else
    resolved_settings="$(readlink -f "$settings_path")"
    s_dir="$(dirname "$resolved_settings")"
    s_perm="$(stat -c '%a' "$resolved_settings" 2>/dev/null || printf '644')"
    s_tmp="$(mktemp "$s_dir/.omarchy-settings.XXXXXX")"
    if grep -q '"workbench\.colorTheme"' "$resolved_settings"; then
      sed -E '/^[[:space:]]*\/\//! s|("workbench\.colorTheme"[[:space:]]*:[[:space:]]*")[^"]*(")|\1Omarchy\2|' \
        "$resolved_settings" >"$s_tmp"
    elif jq -e 'type == "object" and length == 0' "$resolved_settings" >/dev/null 2>&1; then
      printf '{\n  "workbench.colorTheme": "Omarchy"\n}\n' >"$s_tmp"
    else
      sed -E '0,/\{/{s/\{/\{\n  "workbench.colorTheme": "Omarchy",/}' \
        "$resolved_settings" >"$s_tmp"
    fi
    chmod "$s_perm" "$s_tmp"
    if cmp -s "$resolved_settings" "$s_tmp"; then
      rm -f "$s_tmp"
    else
      mv "$s_tmp" "$resolved_settings"
    fi
  fi
fi
