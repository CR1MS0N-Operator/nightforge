# Decisions

This file is the older narrative decision log. Structured current decision
records live in [docs/adr/](adr/README.md); read those first for current
architectural direction. Entries below remain valuable historical context, but
runtime code and the ADRs win when they conflict.

This file records project decisions to keep the workstation reproducible and avoid drift.

## Scope / Direction

- Base platform: Arch Linux (rolling) with a future path to archiso for a distro build.
- Focus: Red Team operator workflows (not a generic pentest distro).
- Reproducible by default: pacman packages + versionable config files.
- Local-first baseline. Cloud/AI is opt-in later (likely as a VM-focused profile).

## Profiles (locked)

1) local-only.profile
- Minimal baseline
- Local-first

2) solo-operator.profile
- Daily-driver profile
- Terminal: Ghostty
- Local-first

3) team-operator.profile
- Standardized, production-grade defaults
- Terminal: Kitty
- tmux included by default

We explicitly do NOT include WezTerm.

## Directory contract (locked)

Standard roots:
- ~/engage
- ~/loot
- ~/notes
- ~/exploitdev
- ~/projects

Engagement layout (per name):
- ~/engage/<name>
- ~/loot/<name>
- ~/notes/<name>
- ~/exploitdev/<name>

## tmux layouts (locked)

- Base operator layout:
  - scripts/tmux-layout.sh

- Per-engagement layout:
  - scripts/tmux-engage.sh <name>

- NightOwl layout (optional, docs-only integration):
  - modules/nightowl/scripts/nightowl-layout.sh

## NightOwl integration approach (locked)

- NightOwl is a separate repo and remains independent.
- NightForge provides:
  - deterministic session layouts
  - directory contract
  - docs for paths and evidence handling
- NightOwl code path:
  - ~/projects/nightowl
- NightOwl run artifacts:
  - ~/engage/nightowl/runs

## S226 Migration Decisions (Niri → Omarchy/Hyprland)

Decided 2026-09-03 during S226 planning session.

### Q1: Migrate to Waybar?
**Superseded**: The completed migration retained Omarchy's shell/bar rather than
shipping a custom Waybar migration. Operator indicators now live in tmux, shell
modules, and Omarchy extensions; no NightForge Waybar package is active. The original
proposal favored Waybar customization, but implementation evidence supersedes it.

### Q2: CUE Schema Strategy
**Superseded**: The CUE/Niri config toolchain was removed rather than ported.
Omarchy plus small Lua override modules became the live configuration path.

### Q3: Go Tools Necessity
**Outcome**: Assessment concluded the custom CUE tools were redundant. The Niri-era
`cmd/cue-*`, `cmd/fidelity-check`, and `cmd/niri-*` tools and `cue/` tree were removed.

### Q4: Theming Script
**Superseded**: No `aether-sync.sh` is active. NightForge uses an Omarchy user
theme (`dotfiles/omarchy-user`) and Omarchy's theme-generation path; specialized
application overrides remain ordinary dotfiles.

### Q5: Screenshot Tools
**Decision**: Use Omarchy screenshot tools (`omarchy-capture-screenshot`, `omarchy-capture-screenshot-window`).
**Rationale**: Already installed and Omarchy-native. Replaces Niri's built-in screenshot actions
and the custom `screenshot.sh` script.

### Q6: Column-Specific Keybindings
**Decision**: Remove column-specific bindings entirely (no mapping).
**Rationale**: Hyprland has no column concept. `toggle-column-tabbed-display`,
`consume-or-expel-window-left/right`, `switch-preset-column-width` have zero equivalent.
Map `maximize-column` → `fullscreen` and `center-column` → `centerwindow` only.

## Container profiles (implemented)

A team-ready container environment is implemented: rootless Podman base
(`toolbox`) plus `ad`, `re`, and `web` profiles with versioned tags and
air-gapped export/import. Runtime mounts only `WORK_DIR` at `/work` in the current
CLI; broader directory-contract mounts are not implemented. See
[technical reference](REFERENCE.md#container-profiles).
