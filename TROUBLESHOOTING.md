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
`dotfiles/omarchy-user/`). Select it with `omarchy-theme-set nightforge` or
through Omarchy's theme menu. Omarchy regenerates app themes from the palette;
restart apps if they cached colors.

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

## Retired TETHER dashboard

The TETHER dashboard (`cmd/harnessd`), its pipeline scripts, and the in-repo
observability stack were retired per
[ADR 0008](docs/adr/0008-retire-tether-and-harnessd.md). Nothing in this
repository builds or serves a dashboard. `cr1ms0n-t3th3r` is the separate
offsec harness project.
