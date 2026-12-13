#!/usr/bin/env bash
# Install tmux plugins at immutable upstream commits. The configuration loads
# these plugins directly; no mutable branch is consulted at tmux startup.
set -euo pipefail
umask 077

PLUGIN_ROOT="${TMUX_PLUGIN_MANAGER_PATH:-$HOME/.tmux/plugins}"

# name|repository|commit|entrypoint
PLUGINS=(
  'tmux-sensible|tmux-plugins/tmux-sensible|25cb91f42d020f675bb0a2ce3fbd3a5d96119efa|sensible.tmux'
  'tmux-resurrect|tmux-plugins/tmux-resurrect|cff343cf9e81983d3da0c8562b01616f12e8d548|resurrect.tmux'
  'tmux-continuum|tmux-plugins/tmux-continuum|0698e8f4b17d6454c71bf5212895ec055c578da0|continuum.tmux'
  'tmux-yank|tmux-plugins/tmux-yank|acfd36e4fcba99f8310a7dfb432111c242fe7392|yank.tmux'
  'tmux-fingers|Morantron/tmux-fingers|fc3c750b8d73ac3e29675aae3b3ac6a00a0718f1|tmux-fingers.tmux'
  'catppuccin-tmux|catppuccin/tmux|32d0a8d95d562dd064a62a09d41af136561ae659|catppuccin.tmux'
)

fail() {
  echo "install-tmux-plugins: $*" >&2
  exit 1
}

for entry in "${PLUGINS[@]}"; do
  IFS='|' read -r name repo commit entrypoint <<< "$entry"
  [[ "$name" =~ ^[A-Za-z0-9._-]+$ ]] || fail "invalid plugin name: $name"
  [[ "$commit" =~ ^[0-9a-f]{40}$ ]] || fail "invalid commit for $name"
  url="https://github.com/$repo.git"
  dest="$PLUGIN_ROOT/$name"

  mkdir -p -- "$PLUGIN_ROOT"
  chmod 700 "$PLUGIN_ROOT"

  if [[ -L "$dest" ]]; then
    fail "refusing symlinked plugin directory: $dest"
  fi

  if [[ ! -d "$dest/.git" && ! -f "$dest/.git" ]]; then
    [[ ! -e "$dest" ]] || fail "non-plugin path already exists: $dest"
    git clone -q --filter=blob:none "$url" "$dest"
  else
    origin="$(git -C "$dest" remote get-url origin 2>/dev/null || true)"
    case "$origin" in
      "https://github.com/$repo"|"https://github.com/$repo.git"|"git@github.com:$repo"|"git@github.com:$repo.git") ;;
      *) fail "$dest origin is $origin, expected $url" ;;
    esac
  fi

  if [[ -n "$(git -C "$dest" status --porcelain 2>/dev/null || true)" ]]; then
    fail "$dest has local or untracked changes; refusing to use or overwrite them"
  fi

  if [[ "$(git -C "$dest" rev-parse HEAD 2>/dev/null || true)" != "$commit" ]]; then
    git -C "$dest" cat-file -e "$commit^{commit}" 2>/dev/null || git -C "$dest" fetch -q origin "$commit"
    git -C "$dest" checkout -q --detach "$commit"
  fi

  [[ -f "$dest/$entrypoint" ]] || fail "$name does not contain expected entrypoint $entrypoint"
  echo "installed $name @ $commit"
done
