# Troubleshooting

NightForge runs on Omarchy (Arch Linux + Hyprland). This file covers the
desktop pieces NightForge owns; for Omarchy-wide issues see the Omarchy docs.

## Hyprland config errors

**Symptom:** bindings or look-and-feel changes do nothing, or Hyprland logs config errors.

```bash
hyprctl reload
hyprctl configerrors
```

Fix the reported file under `~/.config/hypr/` (deployed from
`dotfiles/hypr/.config/hypr/` via `scripts/apply-dotfiles.sh`).

## Dotfiles not applying

**Symptom:** `~/.config/hypr` or `~/.local/bin` missing NightForge files.

```bash
cd /path/to/nightforge   # your checkout
scripts/apply-dotfiles.sh --dry-run   # preview
scripts/apply-dotfiles.sh             # apply
```

`scripts/apply-dotfiles.sh` is the only supported deployment path; there is no
second deploy script.

## Theme looks wrong

NightForge ships a user theme at
`~/.config/omarchy/themes/nightforge/colors.toml` (source:
`dotfiles/omarchy-user/`). Select it with `omarchy-theme-set nightforge` (or
the Omarchy theme menu, `Super+Ctrl+Space`). Omarchy regenerates app themes
from the palette; restart apps if they cached colors.

## Wallpaper rotation

`wallpaper-rotate.timer` (systemd user timer) calls
`~/.local/bin/wallpaper-rotate.sh` every 15 minutes. It sets the background
through `omarchy-theme-bg-set` (falling back to `awww`/`swww`). Check with:

```bash
systemctl --user status wallpaper-rotate.timer
journalctl --user -u wallpaper-rotate.service -n 50
```

Wallpapers are read from `$NIGHTFORGE_WALLPAPER_DIR` (default
`~/Pictures/wallpapers`).

## TETHER dashboard

```bash
go build ./cmd/harnessd/
./harnessd               # http://127.0.0.1:9191
curl --digest -u operator http://127.0.0.1:9191/api/v1/health
```

The first run creates `~/.config/tether/dashboard-token` (mode `0600`); enter
its contents at curl's password prompt. A browser may briefly retry digest
authentication after a daemon restart, but a restart alone should not require
another login. A persistent `401` means the credential is missing or wrong or
the browser lacks SHA-256 Digest support; a `403` with a loopback message
means the `Host`/`Origin` or mutation CSRF check rejected the request, and
startup failure with
`refusing non-loopback listen_addr` means the configured address is not
loopback-only.

The health endpoint parses `$HOME/local-dashboard/logs/system-health.log` on
each request. The served router has no `/metrics`, `/api/v1/routes`, or
`/api/v1/cost` endpoint.
