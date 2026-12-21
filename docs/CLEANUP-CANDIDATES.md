# Cleanup Candidates

Living cleanup ledger updated during the 2026-12-06 documentation truth pass.
This file should describe current candidates only. Historical evidence belongs
in `docs/archive/`.

## Active candidates

| Priority | Candidate | Current evidence | Suggested next step |
|----------|-----------|------------------|---------------------|
| P1 | Container hardening/reproducibility | `cmd/containerctl` exists, but images are unverified, tool versions float, capabilities are broad, and mount/user-namespace semantics are unfinished | Implement `nightforge-4rh` |
| P1 | Dotfiles package drift | Fixed stow list includes packages for absent tools; live deployment is partial; Hyprland/Omarchy overlays differ from live config | Implement `nightforge-5to`; design selective install/wizard |
| P1 | Engagement/operator workflow validation | first-run engagement/tmux scripts now exist in current `main`, but live validation, zsh-wrapper deployment, and a real MITRE logging interface remain incomplete | Finish validation/integration in `nightforge-1ao` |
| P2 | Orphaned TETHER frontend/handlers | `cmd/harnessd/frontend/`, `internal/handler/`, and `internal/server/` are not wired into the served `internal/api` router | Resolve in `nightforge-0ec` |
| P2 | Stale package inventories | `host-packages.txt`, `explicit-packages.txt`, and `aur-packages.txt` are old snapshots and omit most live explicit packages | Regenerate intentionally, label as snapshots, or remove in `nightforge-98s` |
| P2 | Custom shell drift | Custom QML/wgpu/Rust shell experiments are not live and may assume retired matugen/Niri pipelines | Archive, prune, or redesign deliberately |
| P2 | Sparse planning directories | `10-Stack/` and `80-Operations/` contain research/planning material but little active structure | Decide whether they remain meaningful scaffolding |
| P3 | Live Hyprland autostart drift | Live autostart references missing `mpd.service` and `wallpaper-rotate.timer` | Reconcile live Omarchy config outside this docs-only pass |

## Resolved in this documentation pass

- Obvious point-in-time audits and host snapshots moved to `docs/archive/snapshots/`.
- S226 migration prompts moved to `docs/archive/migration-prompts/`.
- Container docs rewritten around the actual `cmd/containerctl` command surface.
- TETHER docs rewritten around the served `internal/api` router.
- Broken OSINT/API links to missing Zellij and recon README files removed.
- README/ARCHITECTURE/INSTALL/PROFILES/WORKFLOWS/DECISIONS/REFERENCE rewritten
  or corrected against current `main` plus live host measurements.

## Rules

- Do not delete user work without explicit operator approval.
- Distinguish generated state (`data/`) from source.
- If an item requires code behavior changes, track it in Beads rather than
  hiding it in a docs-only cleanup.
