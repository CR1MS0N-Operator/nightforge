# Troubleshooting

NightForge runs on an Omarchy/Hyprland workstation, but repository state and
live deployment are only partially synchronized. Check live state before
applying fixes.

## Hyprland configuration

```bash
hyprctl reload
hyprctl configerrors
hyprctl -j binds
```

The live `~/.config/hypr` directory is currently Omarchy-managed regular files,
not a stow-managed symlink tree. Do not assume edits in `dotfiles/hypr` are
active. Compare files before deploying anything.

## Dotfiles not applying

```bash
./scripts/apply-dotfiles.sh --dry-run
./scripts/apply-dotfiles.sh
```

The script is the canonical entrypoint, but it currently uses a fixed package
list. Expect conflicts where live files already exist as regular files, and
expect some packages to target tools that are not installed. Use the dry run
and select files manually when necessary until case-by-case selection exists.

## Shell mismatch

The audited host uses `/usr/bin/bash` as its login shell and does not have
`zsh` installed, even though zsh dotfile symlinks exist. Operator-terminal and
zsh-oriented docs therefore do not describe active shell behavior unless zsh
and the operator-terminal package are deliberately installed/deployed.

## TETHER dashboard

```bash
go build ./cmd/harnessd/
./harnessd
curl -s http://127.0.0.1:9191/api/v1/health
```

On the audited host there is no `harnessd` process or user service. If port
`9191` does not answer, start the binary manually first. Do not troubleshoot a
systemd unit that does not exist.

## Containers

```bash
./modules/container/scripts/container.sh list
./modules/container/scripts/container.sh build toolbox
./modules/container/scripts/container.sh build web
```

No `offsec-*` images were present on the audited host. If `run` reports a
missing image, build it first. Remember that `run` mounts only the selected
work directory at `/work`; it does not mount all operator roots automatically.

## Screenshots and capture

Omarchy capture commands are the current path:

```bash
command -v omarchy-capture-screenshot omasnap hyprpicker grim slurp wl-copy
```

The older satty/swappy pipeline is retired on the audited host. See
`docs/SCREENSHOT-SYSTEM.md`.

## Wallpaper/service drift

The live Hyprland autostart may still reference missing `mpd.service` and
`wallpaper-rotate.timer` units. Check actual units before debugging:

```bash
systemctl --user list-unit-files | rg 'mpd|wallpaper|harnessd|podman'
systemctl --user status podman-restart.service
```

Those stale launch attempts are configuration drift, not evidence that the
services exist.
