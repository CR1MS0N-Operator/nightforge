# NightForge Installation Guide

> See [README.md](../README.md#quick-start) for Quick Start instructions.
> See [docs/PROFILES.md](PROFILES.md) for deployment profile details.
> See [docs/SYSTEM-CONFIGURATION.md](SYSTEM-CONFIGURATION.md) for full system configuration.

## Prerequisites

- Arch Linux (base installation)
- `git`, `sudo` access
- ~30GB free disk space
- Internet connection

## Quick Install

```bash
# Clone the repository
git clone https://github.com/CR1MS0N-Operator/nightforge.git
cd nightforge

# Review the manifests selected by the profile
less manifests/base.pacman.txt
less manifests/solo.pacman.txt
less manifests/container.pacman.txt   # only with --with-container

# Dry-run the installer
./install.sh --profile solo-operator --dry-run

# Install (review packages first)
./install.sh --profile solo-operator

# Deploy dotfiles
./scripts/apply-dotfiles.sh

# Build container profiles (optional)
./modules/container/scripts/container.sh build-all

# Run system baseline benchmark
./scripts/benchmark/system-baseline.sh
```

## Manual Install

See [scripts/apply-dotfiles.sh](../scripts/apply-dotfiles.sh) for dotfile deployment.
See [modules/container/scripts/container.sh](../modules/container/scripts/container.sh) for container management.

## Profiles

| Profile | Description |
|---------|-------------|
| `local-only` | Minimal local-first baseline |
| `solo-operator` | Full daily-drive workstation |
| `team-operator` | Standardized team deployment |

## Post-Install

1. From the repository directory, run `scripts/engagement/init-engagement.sh <name> [target]` to initialize your first engagement
2. Run `scripts/tmux-engage.sh <name>` for the engagement workspace
3. See [TROUBLESHOOTING.md](../TROUBLESHOOTING.md) if issues arise
