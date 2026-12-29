---
status: accepted
---

# 0010: Separate workstation dotfiles from agent-harness dotfiles

Dotfile drift checks (`apply-dotfiles.sh --check`) previously conflicted with `cr1ms0n-dotfiles` over agent-harness files (such as `opencode/AGENTS.md`) while also carrying obsolete pre-Omarchy packages. NightForge exclusively owns public-safe OS, compositor, shell, editor, and terminal dotfiles, while `cr1ms0n-dotfiles` exclusively owns agent-harness configuration (`agents-home`, `omp`, `pi`, `dsh`, `rex`, `magpie-skills`).

## Consequences

- Prevents symlink collisions and keeps personal model routing, harness profiles, and skill sync state out of the public NightForge tree.
- Makes `scripts/apply-dotfiles.sh --check` enforceable as a zero-drift gate once the final workstation dotfile and package inventory is locked.
