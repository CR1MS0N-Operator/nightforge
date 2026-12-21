# NightForge Installation Guide

This guide reflects the repository state after the 2026-12-06 documentation
truth pass was reconciled with the concurrent first-run installer work.

## Prerequisites

- Omarchy/Arch Linux workstation
- `git` and `sudo`
- Internet access
- Reviewing package lists before running `sudo pacman`

## What `install.sh` does

`install.sh`:

1. Reads one file from `profiles/*.profile`.
2. Reads the `manifests/*.pacman.txt` files named by that profile.
3. Optionally adds `manifests/container.pacman.txt` when `--with-container` is passed.
4. Runs `pacman -Syu` and installs the resulting deduplicated package list.
5. Creates the standard operator directories:
   `~/engage`, `~/loot`, `~/notes`, `~/exploitdev`, and lowercase `~/projects`.
6. Marks `~/loot` private with mode `0700`.
7. Links `NIGHTFORGE_ROOT` (default `~/.local/share/nightforge`) to the checkout.

It does **not** deploy dotfiles, build containers, install AUR packages, or
create systemd user services.

## Current package profile reality

| Profile | Manifests | Additional package entries |
|---------|-----------|----------------------------|
| `local-only` | `base.pacman.txt` | shared CLI baseline |
| `solo-operator` | `base.pacman.txt`, `solo.pacman.txt` | `ghostty` |
| `team-operator` | `base.pacman.txt`, `team.pacman.txt` | `kitty` |

The shared baseline now includes zsh, Starship, Neovim, yazi, fzf, ripgrep,
fd, zoxide, bat, tmux, stow, Git, jq, htop, eza, and related CLI utilities.
The audited live host has not necessarily consumed that current baseline; in
particular zsh is still absent there even though installing the baseline would
provide it.

`manifests/host-packages.txt`, `manifests/explicit-packages.txt`, and
`manifests/aur-packages.txt` are stale inventories/snapshots, not installer
inputs. Do not treat them as the current live package set.

## Install procedure

```bash
git clone https://github.com/CR1MS0N-Operator/nightforge.git
cd nightforge

# Review the exact package flow first.
cat profiles/solo-operator.profile
cat manifests/base.pacman.txt manifests/solo.pacman.txt

# Preview without changing the system.
./install.sh --profile solo-operator --dry-run

# Optional: preview with host Podman baseline packages.
./install.sh --profile solo-operator --with-container --dry-run

# Apply only after review.
./install.sh --profile solo-operator
```

Use `--yes` only for an unattended pacman invocation.

## Dotfiles

`./scripts/apply-dotfiles.sh` is the canonical stow deployment script:

```bash
./scripts/apply-dotfiles.sh --dry-run
./scripts/apply-dotfiles.sh
```

The script still uses a fixed package list, but current `main` now reclaims
colliding managed regular files into timestamped backups before restowing and
uses `--no-folding` so parent directories remain real directories. Read the
dry-run output first; several packages still target tools that may not be
installed, and case-by-case selection remains future work.

## First engagement and tmux workspace

Current `main` includes the first-run workflow scripts:

```bash
# Initialize and activate an engagement.
./scripts/engagement/init-engagement.sh <name> [target]

# Open its structured tmux workspace.
./scripts/tmux-engage.sh <name>

# Or open the base operator workspace.
./scripts/tmux-layout.sh
```

If zsh dotfiles are deployed and zsh is in use, `new-engagement` and `ts` are
convenience wrappers around the same scripts. On the audited live host zsh is
not installed, so invoke the scripts directly there.

## TETHER prototype

```bash
go build ./cmd/harnessd/
./harnessd
```

The service is not currently installed as a systemd user unit on the audited
workstation. Running the binary manually is the verified path.

## What not to expect

- Container images are not built by `install.sh`; build them separately only
  after reviewing the experimental container docs.
- No CUE export pipeline exists in current `main`; do not apply generated
  config to `~/.config/hypr`.
- No custom repo Quickshell shell is deployed by default.
- The dotfile installer is not yet an interactive case-by-case wizard.

## Post-install checks

```bash
# Verify stow behavior first.
./scripts/apply-dotfiles.sh --dry-run

# Verify shell scripts changed in this repo.
bash -n install.sh scripts/apply-dotfiles.sh scripts/engagement/*.sh scripts/tmux-*.sh

# Verify Go code if working on TETHER.
go vet ./...
go build ./cmd/harnessd/
```
