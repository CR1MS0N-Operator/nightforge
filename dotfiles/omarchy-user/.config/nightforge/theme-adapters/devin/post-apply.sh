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
  # Exit non-zero so theme-adapter marks post_apply_pending and retries on the
  # next refresh even when base colors.toml values are unchanged.
  echo "devin post-apply: missing $generated_theme" >&2
  exit 1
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

# Strip JSONC // and /* */ comments while preserving double-quoted strings and
# newlines so key checks and brace matching never trigger inside comments.
jsonc_strip() {
  awk '
  BEGIN { in_str=0; esc=0; in_block=0 }
  {
    line = $0
    n = length(line)
    out = ""
    i = 1
    while (i <= n) {
      c = substr(line, i, 1)
      nxt = (i < n) ? substr(line, i + 1, 1) : ""
      if (in_block) {
        if (c == "*" && nxt == "/") { in_block = 0; i += 2; continue }
        i++
        continue
      }
      if (in_str) {
        out = out c
        if (esc) { esc = 0 }
        else if (c == "\\") { esc = 1 }
        else if (c == "\"") { in_str = 0 }
        i++
        continue
      }
      if (c == "/" && nxt == "/") { break }
      if (c == "/" && nxt == "*") { in_block = 1; i += 2; continue }
      if (c == "\"") { in_str = 1 }
      out = out c
      i++
    }
    print out
  }' "$1"
}

jsonc_set_key() {
  local file="$1"
  local key="$2"
  local val="$3"
  awk -v key="$key" -v val="$val" '
  BEGIN {
    raw = ""
  }
  {
    raw = raw $0 "\n"
  }
  END {
    # Remove trailing newline only if input file did not end with one (handled below).
    n = length(raw)
    # First pass: locate active key value span or first code opening brace.
    in_str = 0; esc = 0; in_line = 0; in_block = 0
    first_brace = 0
    has_other_key = 0
    found_val_start = 0
    found_val_end = 0
    qkey = "\"" key "\""
    qlen = length(qkey)

    for (i = 1; i <= n; i++) {
      c = substr(raw, i, 1)
      nxt = (i < n) ? substr(raw, i + 1, 1) : ""
      if (in_line) {
        if (c == "\n") in_line = 0
        continue
      }
      if (in_block) {
        if (c == "*" && nxt == "/") { in_block = 0; i++ }
        continue
      }
      if (in_str) {
        if (esc) { esc = 0 }
        else if (c == "\\") { esc = 1 }
        else if (c == "\"") { in_str = 0 }
        continue
      }
      if (c == "/" && nxt == "/") { in_line = 1; i++; continue }
      if (c == "/" && nxt == "*") { in_block = 1; i++; continue }
      if (c == "{" && first_brace == 0) { first_brace = i; continue }
      if (c == "\"") {
        if (first_brace > 0) has_other_key = 1
        if (found_val_start == 0 && substr(raw, i, qlen) == qkey) {
          j = i + qlen
          while (j <= n && substr(raw, j, 1) ~ /[ \t\r\n]/) j++
          if (substr(raw, j, 1) == ":") {
            j++
            while (j <= n && substr(raw, j, 1) ~ /[ \t\r\n]/) j++
            if (substr(raw, j, 1) == "\"") {
              k = j + 1
              kesc = 0
              while (k <= n) {
                kc = substr(raw, k, 1)
                if (kesc) { kesc = 0 }
                else if (kc == "\\") { kesc = 1 }
                else if (kc == "\"") { break }
                k++
              }
              if (k <= n) {
                found_val_start = j + 1
                found_val_end = k - 1
              }
            }
          }
        }
        in_str = 1
      }
    }

    if (found_val_start > 0) {
      printf "%s%s%s", substr(raw, 1, found_val_start - 1), val, substr(raw, found_val_end + 1)
    } else if (first_brace > 0) {
      if (has_other_key) {
        insert = "\n  \"" key "\": \"" val "\","
      } else {
        insert = "\n  \"" key "\": \"" val "\"\n"
      }
      printf "%s%s%s", substr(raw, 1, first_brace), insert, substr(raw, first_brace + 1)
    } else {
      exit 1
    }
  }' "$file"
}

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
  stripped_settings="$(jsonc_strip "$resolved_settings")"
  if [[ "$stripped_settings" != *"{"* || "$stripped_settings" != *"}"* ]]; then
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
    s_work="$(mktemp "$s_dir/.omarchy-settings.work.XXXXXX")"
    s_next="$(mktemp "$s_dir/.omarchy-settings.next.XXXXXX")"
    cp "$resolved_settings" "$s_work"

    keys=("workbench.colorTheme")
    # When autoDetectColorScheme is enabled, Devin Desktop reads preferredDarkColorTheme
    # / preferredLightColorTheme instead of workbench.colorTheme, so keep both on Omarchy
    # without altering the user's autoDetectColorScheme preference.
    if grep -Eq '"window\.autoDetectColorScheme"[[:space:]]*:[[:space:]]*true([[:space:],}]|$)' <<<"$stripped_settings"; then
      keys+=("workbench.preferredDarkColorTheme" "workbench.preferredLightColorTheme")
    fi

    for key in "${keys[@]}"; do
      if ! jsonc_set_key "$s_work" "$key" "Omarchy" >"$s_next"; then
        rm -f "$s_work" "$s_next"
        echo "devin post-apply: failed to update $key in $settings_path" >&2
        exit 1
      fi
      mv "$s_next" "$s_work"
    done

    chmod "$s_perm" "$s_work"
    if cmp -s "$resolved_settings" "$s_work"; then
      rm -f "$s_work"
    else
      mv "$s_work" "$resolved_settings"
    fi
  fi
fi
