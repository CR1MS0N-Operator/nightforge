# System Configuration — NightForge

This document describes the configuration the repository currently ships. It
is not a snapshot of one live workstation; package versions, hardware,
addresses, and runtime state belong in audit output, not here.

## Sources of truth

| Area | Repository source | Deployed location |
|------|-------------------|-------------------|
| Hyprland overrides | `dotfiles/hypr/.config/hypr/` | `~/.config/hypr/` |
| Omarchy theme/menu | `dotfiles/omarchy-user/.config/omarchy/` | `~/.config/omarchy/` |
| Operator terminal | `dotfiles/operator-terminal/.config/operator-terminal/` | `~/.config/operator-terminal/` |
| User services | `dotfiles/systemd/.config/systemd/user/` | `~/.config/systemd/user/` |
| Shell/terminal apps | other `dotfiles/*` packages | `$HOME` via GNU stow |
| Deployment command | `scripts/apply-dotfiles.sh` | run from the checkout |

`install.sh` installs packages only. Dotfiles are deployed separately with:

```bash
scripts/apply-dotfiles.sh --dry-run
scripts/apply-dotfiles.sh
```

## Desktop environment

NightForge uses Omarchy on Hyprland. Niri, Quickshell, Waybar-as-primary-bar,
and Matugen configuration are no longer part of the active tree.

`hyprland.lua` first loads Omarchy's bootstrap and defaults, then these
NightForge modules:

| File | Purpose |
|------|---------|
| `monitors.lua` | monitor layout |
| `input.lua` | keyboard, mouse, touchpad input |
| `bindings.lua` | small operator binding layer |
| `looknfeel.lua` | appearance and behavior preferences |
| `windowrules.lua` | dialog floating, workspace assignments, app polish |
| `autostart.lua` | user services started with the session |

NightForge adds a small operator-specific binding layer for browser launch,
container inspection, and wallpaper rotation. Per the documentation OPSEC
policy, exact operator bindings are not duplicated in docs; inspect the source
file in a trusted checkout when needed. Everything else comes from Omarchy
defaults. Use `omarchy menu keybindings --print` for the live list.

### Window and workspace rules

`windowrules.lua` adds only what Omarchy does not already provide:

- Preferences/Settings dialogs float centered
- browsers open silently on workspace 1
- Obsidian opens silently on workspace 2
- Steam opens silently on workspace 9
- Obsidian uses slight inactive opacity for legibility

### Autostart

The session starts or enables:

- `podman-restart.service` (user service managed outside this repo)
- `wallpaper-rotate.timer`
- `mpd.service`

## Omarchy theme and menu

The user theme is `dotfiles/omarchy-user/.config/omarchy/themes/nightforge/colors.toml`.
Select it with `omarchy-theme-set nightforge` or the Omarchy theme menu.
Omarchy generates application theme files from that palette.

`extensions/omarchy-menu.jsonc` contributes an **Operator tools** menu group.
Entries use `when` guards so missing tools stay hidden:

- Lazygit
- Lazydocker
- btop
- Yazi
- LazySQL
- k9s

Each launches through Omarchy's floating-TUI helper.

## Shell and terminal

The primary interactive shell is zsh with Starship. Repo-managed terminal
configuration includes Ghostty, Kitty, tmux, zsh aliases, Starship, Neovim,
btop, fuzzel/rofi launchers, Mako, GTK, Qt, lock/screenshot helpers, and
`ssh-agent` environment configuration.

### Operator terminal framework

`operator-init.sh` runs for local interactive terminals and is skipped for SSH
sessions. It displays a compact banner/fastfetch header and then executes
every executable module in `~/.config/operator-terminal/modules/`.

Current modules cover:

- VPN, network context, and network speed
- git repository context
- engagement and target context
- container count/health
- tmux sessions
- disk pressure
- lab/workspace mode
- MITRE technique logging
- Obsidian status
- contextual tips

The modules are executable scripts; add or remove modules in the deployed
`modules/` directory and mirror durable changes back into
`dotfiles/operator-terminal/`.

## Engagement and workflow directories

The standard host contract is:

```text
~/engage/       per-engagement working directories
~/loot/         sensitive artifacts (0700)
~/notes/        notes and writeups
~/exploitdev/   exploit development
~/projects/     source and long-term projects
```

`create-engagement.sh` creates per-engagement directories and compatibility
symlinks inside `~/engage/<name>/`; `init-engagement.sh` additionally points
`~/engage/current` at the active engagement. `tmux-engage.sh` creates the
structured `eng-<name>` tmux session. `current`, `base`, and `ops` are
reserved names.

Root overrides are supported through `NIGHTFORGE_ENGAGE_ROOT`,
`NIGHTFORGE_LOOT_ROOT`, `NIGHTFORGE_NOTES_ROOT`, and
`NIGHTFORGE_EXPLOITDEV_ROOT`.

## Containers

The container module builds rootless Podman images:

```text
toolbox
├── web
├── re
└── ad
```

Builds use host networking. Runtime uses bridge networking, adds `NET_RAW`
and `NET_ADMIN`, runs as the image's non-root `operator` user, and mounts only
`WORK_DIR` (default: the caller's current directory) at `/work:z`. It does not
currently pass `--userns=keep-id` or automatically mount all five workflow
roots.

## Existing harnessd dashboard

The repository still ships the legacy/supporting `harnessd` dashboard. It
listens on `127.0.0.1:9191` and serves embedded assets from `web/`.
Its API surface is defined by `internal/api/routes.go`; see
[the technical reference](REFERENCE.md#api) for exact routes. Pipeline data
resolves through `NIGHTFORGE_DATA_DIR`, then
`~/.config/tether/config.json`, then `$HOME/nightforge/data`.

Notable runtime facts:

- health is parsed from `$HOME/local-dashboard/logs/system-health.log` on request
- pipeline outputs are produced by scripts under `scripts/harness/`
- the served router has no `/metrics` endpoint and no `/api/v1/routes` endpoint
- every route returns 403 unless the `Host` header is `127.0.0.1`,
  `localhost` or `[::1]` on the listen port, and `POST`/`DELETE` requests
  with a non-loopback `Origin` return 403
- a non-loopback `listen_addr` requires a bearer token file (`token_file`,
  default `~/.config/tether/token`, mode `0600`); create one with
  `umask 077; head -c 32 /dev/urandom | base64 > ~/.config/tether/token`.
  Remote clients send `Authorization: Bearer <token>`

## Security audit and host hardening

`auditctl` performs the reproducible read-only host/repository audit.
`local-agent-audit` standardizes local-agent execution, baseline diffs, output
ownership, provenance, and reviewer-report filing. Generated audit evidence is
owner-only and must not be committed.

Host-hardening inputs live under `system/hardening/`; the owner runbook is
[docs/security/HOST-HARDENING.md](security/HOST-HARDENING.md). They cover
tailnet-scoped sshd ordering/configuration, Tailscale policy, auditd,
AppArmor, sudo timestamp, PATH ordering, btop capabilities, core dumps,
private TMPDIR, and blocky DNS-over-TLS forwarding. Nothing in this repository
applies those root-level changes automatically.

## Observability

The optional host-metrics stack is `10-layer-stack/observability-stack/`:
Prometheus, Grafana, and node-exporter on loopback ports 31745, 31746, and
31750. It is not started automatically and requires a Grafana admin password
in `.env`. Langfuse tracing is external to this repository at
`127.0.0.1:50598`.

## Backup guidance

Back up the checkout and the deployed user configuration you actually use. At
minimum:

- the NightForge checkout
- `~/.config/hypr/`
- `~/.config/omarchy/`
- shell/editor/terminal configuration deployed from `dotfiles/`
- `~/.config/tether/config.json` when present
- engagement metadata you intentionally retain

Do not back up or copy audit evidence, telemetry, loot, or secrets into the
repository.
