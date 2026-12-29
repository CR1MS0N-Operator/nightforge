# Wallpaper Rotation Theme Policy

`rotation-policy` switches Wallpaper Reel's active theme-sync hook
(`~/.config/omarchy/hooks/wallpaper-reel-changed.d/10-theme-sync`) between
**follow** and **hold** modes using only `REEL_THEME_SYNC_*` variables in
`~/.config/omarchy/wallpaper-reel-theme-sync.env`. It never edits or removes
`10-theme-sync`, and switching modes removes no files.

## Default Mode

The default mode is **follow** (`REEL_THEME_SYNC_OUTPUT=""`), matching the
current live configuration so Wallpaper Reel keeps updating Omarchy/Aether and
re-syncing Infinitary through `~/.config/omarchy/hooks/theme-set.d/`
(`50-infinitary-sync` and, when installed, `60-theme-adapters`).

## How Both Modes Work

`10-theme-sync` (versioned at
`dotfiles/omarchy-user/.config/omarchy/hooks/wallpaper-reel-changed.d/10-theme-sync`)
sources `~/.config/omarchy/wallpaper-reel-theme-sync.env` (or
`$REEL_THEME_SYNC_CONFIG`) on every event and has no dedicated hold flag. When
invoked under `NoNewPrivileges=yes` (such as from `wallpaper-reel.service`), it
detaches `omarchy theme set` through a transient `systemd-run --user` service
so Omarchy's passwordless browser-policy and boot-splash retints run with
`NoNewPrivs=0` without weakening `wallpaper-reel.service`. It
checks `REEL_THEME_SYNC_OUTPUT` before inspecting the media path, acquiring
locks, extracting video frames, calling `aether --generate`, or running
`omarchy theme set`:

- **Follow mode** (`REEL_THEME_SYNC_OUTPUT=""`, or a pinned monitor connector
  such as `DP-1`): lets `10-theme-sync` apply matching theme directories or
  regenerate Aether palettes and invoke `omarchy theme set`, which runs every
  hook in `theme-set.d/`.
- **Hold mode** (`REEL_THEME_SYNC_OUTPUT=__nightforge_hold__`): matches no real
  monitor connector, so `10-theme-sync` exits `0` immediately and leaves the
  active palette intact across rotations, manual changes, and workspace
  switches.

When switching from a pinned monitor output (for example `DP-1`) into hold
mode, `rotation-policy` stores that output in `REEL_THEME_SYNC_PREV_OUTPUT` and
restores it when switching back to follow mode. Every unrelated line, comment,
and `REEL_THEME_SYNC_*` setting is preserved verbatim.

## Usage

Copy the default template if no env file exists yet:

```bash
cp dotfiles/omarchy-user/.config/omarchy/wallpaper-reel-theme-sync.env.example \
  ~/.config/omarchy/wallpaper-reel-theme-sync.env
```

Build the CLI:

```bash
go build -o ~/.local/bin/rotation-policy ./cmd/rotation-policy
```

Commands:

```bash
rotation-policy status                 # show active mode and env settings
rotation-policy status --format json   # machine-readable status
rotation-policy set hold               # keep active palette through rotations
rotation-policy set follow             # resume Aether/theme-dir sync + Infinitary
rotation-policy toggle                 # flip between hold and follow
rotation-policy --dry-run set hold     # preview without writing
```

Optional flags:

- `--config <path>` — env file path (defaults to `$REEL_THEME_SYNC_CONFIG`,
  `$XDG_CONFIG_HOME/omarchy/wallpaper-reel-theme-sync.env`, or
  `~/.config/omarchy/wallpaper-reel-theme-sync.env`).
- `--hook <path>` — read-only hook path for `status` presence reporting.
- `--home <dir>` — base directory for protected-path checks.
- `--format <text|json>` — output format (default `text`).
- `--dry-run` — compute and report the next state without writing disk.

## Safety Guarantees

- Refuses to write inside `/usr/share/omarchy`, `~/.config/omarchy/hooks/`,
  `~/.config/omarchy/themed/`, `~/.local/state/omarchy/current/theme`,
  `~/.local/state/omarchy/current/theme.name`, or any path resolving to
  `10-theme-sync`.
- Writes atomically via a temporary file in the same directory (`Write`,
  `Sync`, `Close`, `Rename`), preserving existing file permissions.
- Single-quotes non-plain values so sourcing the env file cannot execute shell
  expansions.
- Never removes the env file or any hook file.
