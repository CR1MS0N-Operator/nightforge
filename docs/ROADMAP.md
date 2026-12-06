# Roadmap

NightForge evolves in two tracks: the **workstation** (reproducible host,
desktop configuration, toolchains) and the **validation platform** (harness,
observability, measurement). This file is forward-looking. It does not treat
missing scripts or unverified subsystems as complete.

## Workstation track

### Now — documentation and live-state reconciliation

- Finish the README/docs truth pass tracked in `ai-lab-vault-kpfn`.
- Archive point-in-time snapshots and migration prompts instead of presenting
  them as current instructions.
- Correct install, container, workflow, desktop, and operator-terminal docs
  against measured live state.

### Next — dotfile deployment model

- Audit each stow package against installed tools and live symlinks
  (`nightforge-5to`).
- Decide which packages are core, optional, or retired.
- Implement case-by-case package selection.
- Longer term: interactive installer wizard, likely TUI first and possibly GUI.

### Next — container hardening

- Keep the container system as experimental until images build and run in a
  reproducible verified workflow.
- Pin or control tool versions, especially Go-installed recon tools.
- Design correct rootless user namespace and `/work` mount semantics.
- Replace broad capabilities and `chmod 777` guidance with least-privilege
  per-profile controls.
- Make network isolation claims honest and testable.
- Tracked in `nightforge-4rh`.

### Next — engagement/operator workflow

- Validate the first-run `init-engagement`, `tmux-layout.sh`,
  `tmux-engage.sh`, and `tmux-session.sh` workflows on the live host
  (`nightforge-1ao`).
- Implement or intentionally remove the remaining MITRE logging interface and
  operator-terminal integration gaps.

### Later — archiso / reproducible workstation image

- Only after package profiles, dotfile selection, and live-state validation
  are trustworthy.
- Solo and team flavors remain possible but are not currently implemented.

## Validation platform track

### Current

- TETHER Go prototype builds and serves the routes documented in
  `docs/REFERENCE.md`.
- Pipeline scripts exist under `scripts/harness/` and generate evidence under
  `data/` when run.
- Optional host-metrics observability stack exists under
  `10-layer-stack/observability-stack/`.

### Next

- Decide the future of orphaned legacy TETHER handlers/frontend
  (`nightforge-0ec`).
- Continue the Rust-service direction required by the language policy without
  claiming the Go service is already retired (`nightforge-i9s`, `nightforge-t9u`).
- Build benefit-measurement layers only after evidence inputs and routing are
  stable.

## Explicit non-claims

- The deterministic tmux layout system exists in current `main`, but live-host validation is still pending.
- The CUE/Niri migration is not active.
- No custom repo shell is the live desktop shell.
- Container images are not currently verified engagement infrastructure.
- Package inventory manifests are stale snapshots until regenerated.
