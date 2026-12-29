# Opt-In Media and Creative Theme Adapters

These folders are installed as regular files under
`${XDG_CONFIG_HOME:-~/.config}/nightforge/theme-adapters/` and run through the
`theme-adapter` CLI and `60-theme-adapters` hook. They stay outside
`scripts/apply-dotfiles.sh`'s `PACKAGES` list because `stow --no-folding`
symlinks leaf files outside the adapter folder, which `theme-adapter`
intentionally rejects during containment checks.

## Included Adapters

| Adapter | Destination | App Opt-In |
| --- | --- | --- |
| `cava` | `~/.config/cava/themes/omarchy` | Set `theme = 'omarchy'` under `[color]` in `~/.config/cava/config`. `post-apply.sh` sends `SIGUSR2` to running `cava` processes. |
| `satty` | `~/.config/satty/omarchy.css` | Add `@import url("omarchy.css");` at the top of `~/.config/satty/overrides.css`. Separate file preserves existing unmanaged `overrides.css`. |
| `mpv` | `~/.config/mpv/omarchy.conf` | Add `include=~~/omarchy.conf` to `~/.config/mpv/mpv.conf`. |
| `imv` | `~/.config/imv/omarchy.conf` | Copy/merge the `[options]` block into `~/.config/imv/config` (`imv` has no `include` directive and expects 6-digit hex without `#`). Separate file preserves existing `[binds]`. |

## Install

```bash
mkdir -p ~/.config/nightforge/theme-adapters
cp -r dotfiles/theme-adapters/.config/nightforge/theme-adapters/{cava,satty,mpv,imv} \
  ~/.config/nightforge/theme-adapters/
chmod 0755 ~/.config/nightforge/theme-adapters/cava/post-apply.sh
```

## Verify and Configure

```bash
theme-adapter --only cava,satty,mpv,imv --dry-run --format json
theme-adapter --only cava,satty,mpv,imv --skip mpv,imv --dry-run --format json
```

To disable one adapter without deleting it, set `"enabled": false` in its
`config.json` and run `omarchy-theme-refresh`.
