# Install Profiles

Profiles are pacman-manifest composition files consumed by `install.sh`. They
install the command-line workstation baseline; they do not deploy dotfiles,
build containers, or produce a complete desktop image by themselves.

## Available profiles

### `local-only`

```text
manifests/base.pacman.txt
```

Current baseline entries include zsh and zsh plugins, Starship, Neovim, yazi,
fzf, ripgrep, fd, zoxide, bat, tmux, stow, Git, jq, htop, eza, and supporting
CLI utilities.

### `solo-operator`

```text
manifests/base.pacman.txt
manifests/solo.pacman.txt
```

Adds `ghostty` to the shared baseline.

### `team-operator`

```text
manifests/base.pacman.txt
manifests/team.pacman.txt
```

Adds `kitty` to the shared baseline. tmux is already installed by the baseline;
the team profile no longer owns that dependency.

## Optional container baseline

Passing `--with-container` appends `manifests/container.pacman.txt`. That file
is a host Podman/rootless-container dependency list only. It does not build
the experimental offensive container images.

## Stale inventory files

These files are not profile inputs and should not be read as the current live
host package set:

- `manifests/host-packages.txt`
- `manifests/explicit-packages.txt`
- `manifests/aur-packages.txt`

They are old inventories that still mention removed tools such as Niri,
matugen, Rofi, and swappy while omitting much of the live explicit package set.

## Install behavior notes

- `install.sh` ignores comments and blank lines in manifests.
- `--dry-run` prints package and directory actions without changing the host.
- The installer creates the standard lowercase operator directories and links
  `NIGHTFORGE_ROOT` (default `~/.local/share/nightforge`) to the checkout.
- Dotfiles require a separate `./scripts/apply-dotfiles.sh` run.
- The audited live host has not necessarily consumed the current profile:
  zsh is still absent there even though the current baseline would install it.
