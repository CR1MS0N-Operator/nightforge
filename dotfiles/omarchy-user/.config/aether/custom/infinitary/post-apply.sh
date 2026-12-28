#!/bin/bash
# Aether skips Omarchy's theme-set.d hooks when the generated theme name is
# unchanged, so refresh Infinitary from the custom-app post-apply hook too.
# Both entry points call the same idempotent helper.

set -euo pipefail

bin="${INFINITARY_THEME_SYNC_BIN:-$HOME/.local/bin/infinitary-theme-sync}"
[[ -x "$bin" ]] || exit 0

state_dir="${XDG_STATE_HOME:-$HOME/.local/state}/nightforge"
mkdir -p "$state_dir"
# Aether does not wait for post-apply.sh and reaps its children on CLI exit,
# so run the helper in its own transient user unit when systemd is available.
if command -v systemd-run >/dev/null 2>&1; then
  systemd-run --user --collect "$bin" --settle aether >/dev/null 2>>"$state_dir/infinitary-theme-sync.log"
else
  "$bin" --settle aether >/dev/null 2>>"$state_dir/infinitary-theme-sync.log"
fi
