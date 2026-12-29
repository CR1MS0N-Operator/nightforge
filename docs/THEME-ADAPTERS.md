# Theme Adapter Registry

`theme-adapter` is an opt-in folder registry runner for applications that
Omarchy does not theme natively. It edits zero Omarchy-owned files and runs
alongside native Omarchy theming from one additive `theme-set.d` hook.

## Native-First Boundary

Check Omarchy's built-in templates and `omarchy-theme-set-*` scripts first.
Keep natively supported apps on Omarchy (using a single `*.tpl` override under
`~/.config/omarchy/themed/` when an output needs adjustment). Add a folder to
this registry only for uncovered apps.

When a local adapter proves broadly useful, contribute it upstream as an
Omarchy template or retint script and disable or remove the local folder.

## Registry Layout

The default registry lives at `${XDG_CONFIG_HOME:-~/.config}/nightforge/theme-adapters/`
(configurable with `--registry`). Each app gets one subdirectory containing:

```text
<registry>/<app>/
├── config.json
├── <template>
└── post-apply.sh    # optional
```

### `config.json`

```json
{
  "enabled": true,
  "template": "theme.conf.tpl",
  "destination": "~/.config/example-app/theme.conf",
  "app_config_dir": "~/.config/example-app",
  "post_apply": "post-apply.sh"
}
```

| Field | Required | Meaning |
| --- | --- | --- |
| `enabled` | opt-in (`false` if omitted) | Enables or disables the adapter folder. |
| `template` | yes (when enabled) | Template filename relative to the adapter folder. |
| `destination` | yes (when enabled) | Absolute path or `~/...` target file. |
| `app_config_dir` | no | Presence check directory; defaults to the parent of `destination`. |
| `post_apply` | no | Hook script relative to the adapter folder; defaults to `post-apply.sh` when present. |

Unknown fields in `config.json` are rejected. `template` and `post_apply` must
resolve inside their adapter folder.

### Templates

Colors are read from `omarchy-theme-color --all` (or parsed directly from
`--colors-file` when `--color-cmd ""` is passed). Supported placeholders:

- `{key}` — exact value for any resolved semantic key (for example `{background}`, `{foreground}`, `{accent}`, `{color1}`, `{mode}`).
- `{key.strip}` — same value with a leading `#` removed (for hex colors).
- `{theme_name}` — theme slug passed via `--theme` or the first positional argument.

Unrecognized `{...}` sequences are left unchanged so CSS, JSON, and shell
braces pass through untouched.

## Add or Remove an App

1. **Add:** create `<registry>/<app>/` with `config.json` (`"enabled": true`), its template, and optional `post-apply.sh`, then run `omarchy-theme-refresh`.
2. **Disable:** set `"enabled": false` in `config.json`, then run `omarchy-theme-refresh`.
3. **Remove:** move or delete `<registry>/<app>/`, then run `omarchy-theme-refresh`.

Disabling or removing an adapter deletes its destination only when `state.json`
records that `theme-adapter` created it and its SHA-256 still matches the last
written file. Pre-existing or user-edited files are never deleted.

## Flags

```text
theme-adapter [flags] [theme-name]

--registry <dir>      Registry root (default: $XDG_CONFIG_HOME/nightforge/theme-adapters)
--state <file>        Ownership manifest (default: $XDG_STATE_HOME/nightforge/theme-adapter/state.json)
--home <dir>          Base directory for ~/ expansion and Omarchy protected paths
--theme <slug>        Theme slug for {theme_name} and post-apply.sh
--color-cmd <bin>     Color resolver command (default: omarchy-theme-color; empty parses --colors-file)
--colors-file <path>  Optional path to colors.toml
--only <csv>          Run only listed adapter folders (does not treat others as removed)
--skip <csv>          Skip listed adapter folders
--protect <csv>       Extra protected path prefixes that may never be written or removed
--dry-run             Print the exact planned file set without writing, removing, or running hooks
--format <text|json>  Output format (default: text)
--replace-existing    Adopt and replace an existing unmanaged file at destination
--no-post-apply       Skip post-apply.sh scripts
--hook-timeout <dur>  Timeout for color lookup and each post-apply.sh (default: 15s)
```

Preview without touching disk:

```bash
theme-adapter --dry-run --format json
```

## Hook Installation

The additive hook lives at
`dotfiles/omarchy-user/.config/omarchy/hooks/theme-set.d/60-theme-adapters`.
Install the binary and hook without modifying any Omarchy-owned files:

```bash
go build -o ~/.local/bin/theme-adapter ./cmd/theme-adapter
omarchy hook install theme-set dotfiles/omarchy-user/.config/omarchy/hooks/theme-set.d/60-theme-adapters
```

Optional environment overrides accepted by the hook:
`THEME_ADAPTER_BIN`, `THEME_ADAPTER_REGISTRY`, `THEME_ADAPTER_STATE`,
`THEME_ADAPTER_ONLY`, `THEME_ADAPTER_SKIP`, `THEME_ADAPTER_COLOR_CMD`,
`THEME_ADAPTER_COLORS_FILE`, `THEME_ADAPTER_NO_POST_APPLY`, and
`THEME_ADAPTER_DRY_RUN`.

## Safety Guarantees

- Refuses any destination (or symlink target, including dangling symlinks)
  inside `/usr/share/omarchy`, `~/.config/omarchy/themed`,
  `~/.config/omarchy/hooks/theme-set.d`,
  `~/.local/state/omarchy/current/theme`, or
  `~/.local/state/omarchy/current/theme.name`.
- Skips adapters whose app config directory does not exist without creating it.
- Writes destinations and `state.json` atomically (`CreateTemp`, `Sync`, `Close`,
  `Rename` in the target directory).
- Runs adapters in sorted folder order; a failing `post-apply.sh` is reported
  without stopping remaining adapters.
- Refuses to overwrite unmanaged existing files unless `--replace-existing` is set.

## Zen Browser Opt-In Adapter

The Zen Browser adapter template lives at
`dotfiles/theme-adapters/.config/nightforge/theme-adapters/zen/` (outside
`dotfiles/omarchy-user/` so regular files are copied instead of stow
`--no-folding` leaf symlinks, which `resolveContainedFile` intentionally
rejects).

It ships with `"enabled": false` and a `PROFILE_DIR` placeholder so no local
profile identifier is committed and no browser profile is modified until opted
in:

1. Copy the folder into `~/.config/nightforge/theme-adapters/zen/`.
2. Replace `PROFILE_DIR` in `config.json` with the active profile directory
   from `~/.config/zen/profiles.ini` and set `"enabled": true`.
3. Preview with `theme-adapter --only zen --dry-run --format json`.
4. Run `omarchy-theme-refresh` (or `theme-adapter --only zen`) to generate
   `userChrome.css`. Existing `zen-themes.css` (Zen Mods) is never modified.
5. Enable `toolkit.legacyUserProfileCustomizations.stylesheets` in
   `about:config` or the profile's `user.js`, then restart Zen Browser so it
   loads `userChrome.css`.

## Browser Policy and GTK Notes

- **Managed browser policy and splash sync under `NoNewPrivileges`:**
  `wallpaper-reel.service` runs with `NoNewPrivileges=yes`, which blocks
  `sudo` and `pkexec` inside `omarchy-theme-set-browser-policy` and
  `omarchy-theme-set-splash-colors` when `omarchy theme set` is forked directly
  from that service. `dotfiles/omarchy-user/.config/omarchy/hooks/wallpaper-reel-changed.d/10-theme-sync`
  detects non-zero `NoNewPrivs` in `/proc/self/status` and detaches
  `omarchy theme set` via a transient `systemd-run --user` service (not
  `--scope`, which would inherit `NoNewPrivs=1`) with `OMARCHY_THEME_WAIT=1`
  so the user service manager forks the theme switch with `NoNewPrivs=0` and
  waits for deferred retints before unit cleanup while `wallpaper-reel.service`
  keeps `NoNewPrivileges=yes`. Passwordless sudoers rules
  (`/etc/sudoers.d/omarchy-theme-browser` and
  `/etc/sudoers.d/omarchy-theme-splash`) then update
  `/etc/{brave,chromium}/policies/managed/color.json` and
  `/var/lib/omarchy/login/colors` on rotation.
- **GTK `gtk.css` import:** Omarchy does not ship a `gtk.css.tpl` template or
  generate a `gtk.css` inside `~/.local/state/omarchy/current/theme/`. Do not
  add an `@import` targeting a nonexistent Omarchy `gtk.css` to
  `~/.config/gtk-{3,4}.0/gtk.css`; leave existing rules (such as Nautilus
  overrides) intact. Some third-party themes include an optional static
  `gtk.css`, which Omarchy does not load automatically.

## Agents & IDEs Adapters (`antigravity`, `devin`)

Opt-in adapter folders live under
`dotfiles/omarchy-user/.config/nightforge/theme-adapters/`:

| Folder | App architecture | Managed sidecar | `post-apply.sh` target |
| --- | --- | --- | --- |
| `antigravity` | Standalone Electron app (not a VS Code fork) | `~/.config/Antigravity/omarchy-theme.json` | Merges `userSettings.themeMode` and `customThemeSeedsDark`/`customThemeSeedsLight` in `~/.gemini/config/config.json` (preserving mode `0600` and all other keys) plus `hubSurfaceBackgroundColor` in `~/.config/Antigravity/app_storage.json` |
| `devin` | VS Code/Electron fork (`dataFolderName: ".devin"`) | `~/.config/Devin/omarchy-theme.json` | Installs `local.omarchy-theme` into `~/.devin/extensions/omarchy-theme/` (creating that extension directory when missing), updates `~/.devin/extensions/extensions.json`, clears stale `.obsolete` entries, sets `"workbench.colorTheme": "Omarchy"` in `~/.config/Devin/User/settings.json` (plus `workbench.preferredDarkColorTheme` and `workbench.preferredLightColorTheme` when `window.autoDetectColorScheme` is `true`, leaving that setting unchanged), and preserves JSONC comments |

Both adapters keep coverage configurable with `--only` and `--skip`, require
`jq`, validate existing target files before writing, and skip absent config
files (`config.json`, `app_storage.json`, and `User/` when not yet initialized)
without creating stray config directories. Running applications may need a
restart to pick up newly merged settings. When `theme-adapter` is rebuilt from
this branch, failed `post-apply.sh` runs set `post_apply_pending` in
`state.json` so the next refresh retries automatically even if base colors did
not change, and templates referencing `{theme_name}` receive `""` instead of a
literal placeholder when `--theme` is omitted.

Preview without touching disk:

```bash
theme-adapter --only antigravity,devin --dry-run --format json
```

To enable locally, copy the desired folder(s) into
`~/.config/nightforge/theme-adapters/` (or pass
`--registry dotfiles/omarchy-user/.config/nightforge/theme-adapters` for dry-runs),
then run `omarchy-theme-refresh`. Setting `"enabled": false` or removing the
folder stops future syncing and removes only the `theme-adapter`-owned sidecar
(`omarchy-theme.json`); previously merged keys in `config.json`,
`app_storage.json`, `extensions.json`, and `User/settings.json` stay untouched.

### Non-Overlap with `50-infinitary-sync`

The two `theme-set.d` hooks are completely disjoint:

- `50-infinitary-sync` runs `~/.local/bin/infinitary-theme-sync` and logs to
  `~/.local/state/nightforge/infinitary-theme-sync.log`. It only updates the
  Infinitary desktop app theme and references zero paths under
  `~/.config/Antigravity`, `~/.gemini`, `~/.config/Devin`, or `~/.devin`.
- `60-theme-adapters` runs `~/.local/bin/theme-adapter` and logs to
  `~/.local/state/nightforge/theme-adapter.log`. The `antigravity` and `devin`
  adapter folders touch zero Infinitary config files and zero Aether
  `custom/infinitary` files.

### Upstream PR Path

- **Devin (`omarchy-theme-set-vscode`):** `devin-desktop` (`1.149.1` VS Code
  base, `dataFolderName: ".devin"`) is a genuine VS Code fork missed by
  `/usr/bin/omarchy-theme-set-vscode`, which currently handles `code`,
  `code-insiders`, `codium`, and `/usr/bin/cursor`. Upstream PR target:
  `https://github.com/omacom/omarchy` — add:

  ```bash
  if ! omarchy-toggle-enabled skip-devin-theme-changes; then
    set_theme "devin-desktop" "$HOME/.config/Devin/User/settings.json" "$HOME/.devin/extensions"
  fi
  ```

  Once merged and shipped in Omarchy, disable or remove the local `devin`
  adapter folder.
- **Antigravity (separate retint script, not `omarchy-theme-set-vscode`):**
  Current Antigravity Desktop (`2.43.1-1`) is a standalone Electron app with no
  `~/.config/Antigravity/User/settings.json` or `~/.antigravity/extensions/`.
  Its upstream Omarchy path is a dedicated `omarchy-theme-set-antigravity`
  retint script in `https://github.com/omacom/omarchy` that updates
  `userSettings.themeMode` / `customThemeSeeds{Dark,Light}` in
  `~/.gemini/config/config.json` (mode `0600`) and
  `hubSurfaceBackgroundColor` in `~/.config/Antigravity/app_storage.json` — or
  native file-based custom theme support in Antigravity itself.
