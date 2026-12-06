# Decisions

This file separates active operator decisions from superseded decisions that
are often quoted as if they were still current. Live measurements outrank older
text.

## Active decisions

| Decision | Status |
|----------|--------|
| Use Omarchy/Hyprland as the live desktop | Active |
| Use the stock Omarchy shell for the live bar/shell experience | Active |
| Treat custom repo Quickshell/wgpu shell work as experimental or historical unless deliberately revived | Active |
| Use `scripts/apply-dotfiles.sh` as the canonical dotfiles entrypoint | Active, with caveats |
| Move toward case-by-case dotfile selection and eventually an interactive installer wizard | Planned |
| Keep the container system as active-but-experimental | Active |
| Treat point-in-time host snapshots and migration prompts as archive material | Active |
| Resolve model/provider routing live rather than pinning live model IDs in documentation | Active |
| Treat generated `data/` as evidence, not source | Active |

## Desktop decisions

### Hyprland over Niri

Status: **active**. The audited workstation runs Hyprland through Omarchy.
Niri is absent and Niri-era configuration is historical.

### Stock Omarchy shell for now

Status: **active as live state**. The running shell is Omarchy's packaged
shell. Custom QML and Rust/wgpu shell experiments are not deployed.

### Waybar migration note

The older S226 decision to migrate to Waybar is **superseded**. Waybar is not
installed and is not the live shell direction.

## Dotfile decisions

`scripts/apply-dotfiles.sh` is canonical because it is the remaining supported
stow entrypoint. `scripts/deploy.sh` is retired and absent.

The current script uses a fixed package list. That is a transitional mechanism,
not the desired operator experience. The intended direction is:

1. audit each package against live state,
2. support case-by-case selection,
3. eventually provide an interactive install wizard, likely TUI first and
   possibly GUI later.

Until that exists, docs must warn that the script can touch packages for tools
that are absent or configs that exist as regular files.

## Container decisions

The `toolbox`/`ad`/`re`/`web` container direction is **kept, but experimental**.
`cmd/containerctl` implements the command surface; it is not yet a verified
reproducible engagement platform.

The operator directory roots remain a host workflow contract:

```text
~/engage
~/loot
~/notes
~/exploitdev
~/projects
```

They are **not** automatically mounted by the current container runtime. `run`
mounts one selected work directory at `/work`. Any future directory-contract
mount design must be explicit and measured; it should not be retroactively
described as already implemented.

Container hardening/reproducibility work is tracked in Beads issue
`nightforge-4rh`.

## Workflow decisions

Current `main` implements `scripts/tmux-layout.sh`, `scripts/tmux-engage.sh`,
`scripts/tmux-session.sh`, `scripts/engagement/create-engagement.sh`, and
`scripts/engagement/init-engagement.sh`. Treat these as implemented repo
workflows that still require live-host validation; the audited host has not yet
initialized the operator directories or zsh-based wrappers. The remaining gap
is integration hardening plus a real MITRE logging interface, tracked in Beads
issue `nightforge-1ao`.

## TETHER language direction

The current TETHER service is Go and predates the 2026-11-01 language policy.
Because it is a long-lived service, future first-party implementation should
follow the Rust tier of that policy. That direction does not make the existing
Go implementation invalid today, and this document does not claim the Rust
migration is complete.

## Superseded or historical decisions

| Older decision | Current status |
|----------------|----------------|
| Niri compositor migration | Superseded; Niri is absent |
| Matugen pipeline | Superseded; matugen is absent |
| Waybar shell/bar migration | Superseded by stock Omarchy shell |
| Zellij workflow documentation | Removed/obsolete; tmux is the multiplexer direction |
| CUE/Niri config migration | Removed/absent from current `main`; treat old material as historical |
| Automatic five-root container mounts | Never implemented in current `cmd/containerctl`; not active |
