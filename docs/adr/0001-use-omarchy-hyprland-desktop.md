# ADR 0001: Use Omarchy/Hyprland as the desktop base

- Status: Accepted
- Date: 2026-09-03
- Implementation evidence: [dotfiles/hypr](../../dotfiles/hypr/), [dotfiles/omarchy-user](../../dotfiles/omarchy-user/), [scripts/apply-dotfiles.sh](../../scripts/apply-dotfiles.sh)

## Context

NightForge previously carried a Niri/Quickshell/Matugen-oriented desktop
configuration and a set of custom migration tooling. That path made the
repository responsible for too much desktop shell behavior, duplicated upstream
work, and left migration docs describing components that were no longer the
live environment.

Omarchy already provides an opinionated Arch/Hyprland desktop baseline,
including compositor defaults, shell/bar behavior, menus, capture tooling, and
application theme generation. NightForge needs a smaller operator-specific
layer, not a parallel desktop shell.

## Decision

Use Omarchy on Hyprland as the desktop base. NightForge ships only:

- Hyprland override modules under `dotfiles/hypr/.config/hypr/`;
- a NightForge user theme and guarded menu entries under
  `dotfiles/omarchy-user/.config/omarchy/`;
- terminal, shell, user-service, and helper dotfiles deployed through GNU Stow;
- operator documentation that points to Omarchy for live defaults.

Do not ship a custom Niri, Quickshell, Matugen, or Waybar-as-primary shell
stack. Do not duplicate exact operator-specific key bindings in public docs;
use Omarchy's live keybinding reference or the trusted source file.

## Consequences

Positive:

- less custom shell code to maintain;
- a clearer boundary between upstream Omarchy behavior and NightForge
  overrides;
- theme generation stays inside Omarchy's supported path;
- documentation can focus on what this repository owns.

Negative / cost:

- Omarchy upgrades can change defaults outside this repository's control;
- Stow collisions must be handled deliberately when upstream files replace
  symlinks;
- live desktop behavior still requires a smoke test on an actual Omarchy
  session because static checks cannot prove compositor behavior.

## Evidence and notes

- The migration questions and superseded answers are in
  [docs/DECISIONS.md](../DECISIONS.md#s226-migration-decisions-niri--omarchyhyprland).
- `dotfiles/hypr/.config/hypr/hyprland.lua` loads Omarchy bootstrap/defaults
  before NightForge override modules.
- `scripts/apply-dotfiles.sh` is the only supported deployment path and uses
  GNU Stow with no tree folding.
- The OPSEC-safe keybinding policy is in [docs/KEYBINDS.md](../KEYBINDS.md).
