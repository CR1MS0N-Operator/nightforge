# Roadmap

NightForge evolves in two tracks: the **workstation** (reproducible host,
desktop shell, toolchains) and the **validation platform** (10-layer harness,
observability, measurement). Completed items are recorded in
[CHANGELOG.md](../CHANGELOG.md); this document tracks what is next.

## Workstation Track

### Phase 1 — Foundation ✅ COMPLETE
- Profile-driven installer
- Deterministic tmux layouts
- Directory contract (engage/loot/notes/exploitdev/projects)
- Minimal Neovim IDE (Telescope + rg/fd)
- Locked decision documentation

### Phase 2 — Workflow Hardening ✅ COMPLETE
- Refine manifests (base vs solo vs team)
- Remove accidental bloat
- Improve tmux ergonomics
- Harden loot handling (permissions + safe defaults)
- Audit enabled services for minimal surface

### Phase 3 — Container Profile Architecture ✅ COMPLETE
- Rootless Podman baseline (no daemon)
- Minimal `toolbox` base image plus `ad`, `re`, and `web` profiles
- `containerctl` build/run/export/import command surface
- Version + date tagging; export/import for air-gapped engagements
- Current runtime mounts only the caller-selected `WORK_DIR` at `/work`;
  broader contract mounts remain a possible hardening/feature follow-up

### Phase 4 — Desktop Shell Modernization ✅ COMPLETE
- Omarchy/Hyprland migration (Niri/Quickshell/Matugen removed)
- Omarchy user theme and menu extensions for NightForge
- Lua-based Hyprland overrides and window/workspace rules
- Ghostty terminal with OPSEC theme switching

### Phase 5 — Config Management (NEXT)
- Validate the Omarchy/Hyprland dotfiles on a live Omarchy session
- Keep `scripts/apply-dotfiles.sh` as the only dotfile deployment path

### Phase 6 — archiso Build (planned)
- Convert profiles → archiso profile
- Minimal ISO build, solo + team flavors
- Live boot + persistence options

## Validation Platform Track

### Phase A — 10-Layer Harness ✅ COMPLETE
- `harnessd` dashboard (Go, `127.0.0.1:9191`) replaces `nightforged`
- Pipeline scripts: failure mining (L4) → proposals (L5) → gates (L6) →
  versioning/rollback (L7) → routing (L8)
- JSONL evidence store under `data/`

### Phase B — Observability Substrate ✅ COMPLETE (rescoped 2026-10-19)
- Prometheus, Grafana, node-exporter (`10-layer-stack/observability-stack/`)
- Host metric collection (loopback-only ports 31745/31746/31750)
- Trace/LLM telemetry moved to the canonical Langfuse on `127.0.0.1:50598`,
  which runs outside this repository. The duplicate Langfuse and the OTel
  Collector (`:31744`) were retired — see
  `10-layer-stack/observability-stack/PORT-REGISTRY-PROPOSAL.md`

### Phase C — Benefit Measurement (NEXT)
- **L9** — FAIR-modeled benefit measurement from validation evidence
  (risk reduction quantified in dollars)
- **L10** — weight update loop from measured benefit back into routing
- Depends on the observability substrate (Phase B) and a stable routing table

## Historical Notes

- The workstation was originally branded `offsec-workstation` (pre-2026);
  docs, branding, and config paths now use **NightForge** — report any
  stragglers as issues.
- Performance work is tracked in [docs/performance-optimization.md](performance-optimization.md).
