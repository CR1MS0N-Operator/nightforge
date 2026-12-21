# Operator Workflows

This document separates the operator workflow contract implemented in current
`main` from live deployment on the audited workstation.

## Standard operator directories

`install.sh` creates these lowercase directories when run:

```text
~/engage
~/loot
~/notes
~/exploitdev
~/projects
```

`~/loot` is marked mode `0700`. On the audited workstation these directories
were still absent during the 2026-12-06 re-check, meaning the current installer
had not been applied there yet.

## tmux workflows

Current `main` implements:

```bash
# Base operator session.
./scripts/tmux-layout.sh

# Structured per-engagement session.
./scripts/tmux-engage.sh <engagement-name>

# Unified launcher/picker.
./scripts/tmux-session.sh [base|<engagement-name>]
```

`tmux-engage.sh` creates the engagement directory contract if needed, then
creates or attaches a session with recon, loot, notes, exploitdev, and server
windows. Tmux itself is configured through `dotfiles/tmux/` and deployed by
`scripts/apply-dotfiles.sh`.

## Engagement tooling

Current `main` implements:

- `scripts/engagement/create-engagement.sh`
- `scripts/engagement/init-engagement.sh`
- `scripts/engagement/README.md`

`create-engagement.sh` creates the standard roots, compatibility symlinks,
`.engagement`, `.target`, `mitre.log`, and a notes template. `init-engagement.sh`
additionally points `~/engage/current` at the engagement and safely migrates a
legacy real `current` directory into `~/engage/.archive/`.

The zsh aliases provide `new-engagement` and `ts` wrappers, but zsh is not
installed on the audited host. Use the scripts directly there.

Still absent: `scripts/engagement/engagement-edit.sh` and a real
`mitre log` command. The existing MITRE pieces create/display logs but do not
yet provide a complete logging interface.

## Recon workflows

`scripts/recon/recon-pipeline-v2.sh` and `scripts/recon/recon-pipeline-v3.sh`
exist. There is no `scripts/recon/README.md`; use
[OSINT-WORKFLOW.md](OSINT-WORKFLOW.md) for the current comparison and caveats.

## Neovim/operator shell

Neovim, zsh, Starship, tmux, and Ghostty dotfiles exist as stow packages. Live
deployment is partial, so verify symlinks before assuming repo state is active:

```bash
ls -l ~/.config/nvim ~/.zshrc ~/.config/starship.toml ~/.config/tmux ~/.config/ghostty 2>/dev/null
```

## Current rule

Repo implementation and live deployment are separate facts. Documentation must
say when a workflow exists but has not yet been applied or validated on the
host.
