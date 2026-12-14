# NightForge roadmap

This roadmap is scoped to work the NightForge repository can own. It is not a
release promise and it does not include roadmaps for C4, Lantern/ACLGuard,
V3IL, Azrael Security, or other separate operator projects.

Status snapshot: 2026-12-13. Completed historical phases remain in
[CHANGELOG.md](CHANGELOG.md); this file tracks forward work only.
[docs/ROADMAP.md](docs/ROADMAP.md) is a compatibility redirect here.

## How to read this roadmap

- **Now** — highest-value work that is ready or nearly ready.
- **Next** — valuable work that needs a decision, validation, or prerequisite.
- **Later** — deliberately deferred; do not treat as active direction.
- **Out of scope** — excluded so docs and implementation do not overclaim.

Each item includes evidence of the current state and an acceptance shape. Dates
are added only when the owner explicitly commits to one.

## Now

### 1. Finish documentation-system consolidation

Current state: the repo has strong canonical documents plus older inventories,
snapshots, migration prompts, and historical audit notes mixed into `docs/`.

Acceptance shape:

- `docs/README.md` accurately classifies canonical, current, legacy, and
  historical material;
- stale operational details in documentation are sanitized or explicitly
  quarantined as historical evidence;
- duplicate roadmap/decision entry points point to one canonical source;
- future docs changes follow the authoring checklist in the documentation
  index.

Why now: public documentation is part of the repository's operational boundary
and the owner has prioritized high-quality docs across the repos.

### 2. Validate the Omarchy/Hyprland deployment on a live workstation

Current state: dotfiles are statically checked in CI, and
`scripts/apply-dotfiles.sh` is the only deployment path, but
[ARCHITECTURE.md](ARCHITECTURE.md) still lists live-session validation as a
known gap.

Acceptance shape:

- dry-run and real Stow deployment complete without unmanaged collisions;
- `hyprctl configerrors` is clean after reload;
- theme selection, wallpaper timer, terminal startup, and core window rules
  are checked on a live Omarchy session;
- the validation result is written as a short runbook entry, not as unverified
  prose.

Why now: desktop correctness is core workstation value and currently rests on
static evidence.

### 3. Record the public-safe workstation demo

Current state: [docs/DEMO-PLAN.md](docs/DEMO-PLAN.md) defines the shot list,
narration arc, and OPSEC preflight.

Acceptance shape:

- a clean demo workspace is prepared with example targets only;
- the workstation install/config flow, engagement layout, container boundary,
  and audit loop are shown without exposing operational details;
- every frame passes the redaction checklist before publication;
- the final video links back to the public docs rather than relying on live
  operator setup.

Why now: the owner wants professional video material, and this repository now
has a concrete plan to record against.

### 4. Decide the container workspace contract

Current state: the runtime mounts only the caller-selected `WORK_DIR` at
`/work:z`; it does not pass `--userns=keep-id` or mount all five workflow
roots. This is documented as a gap in
[ARCHITECTURE.md](ARCHITECTURE.md) and [docs/CONTAINER.md](docs/CONTAINER.md).

Acceptance shape:

- either keep the narrow mount as a deliberate security boundary or implement a
  broader contract;
- user-namespace behavior is decided with file-ownership and isolation
  trade-offs documented;
- the decision is recorded in an ADR and the container docs match the code.

Why now: older docs previously overclaimed the runtime contract; the correct
boundary should be chosen deliberately instead of drifting.

## Next

### 5. Add repeatable validation for documentation and installable surfaces

Current state: CI covers Go build/vet/tests, govulncheck, and shell syntax. It
does not validate Markdown links, Mermaid/SVG correctness, profile manifest
references, or installer dry-run behavior.

Acceptance shape:

- a lightweight CI or local validation path catches broken repo-relative doc
  links and malformed SVG;
- installer/profile references are checked without changing the host;
- validation remains fast enough for routine PRs.

### 6. Decide the maintenance mode for harnessd

Current state: `harnessd` works as a legacy supporting dashboard, but it has
no `/metrics` endpoint and no active consumer requiring new API surfaces.

Acceptance shape:

- either document it as maintenance-mode with no planned expansion, or name a
  concrete consumer and implement only the needed surface;
- if metrics are needed, `/metrics` is registered on the served router and
  documented;
- if not, observability docs stop implying future harnessd metrics work.

### 7. Improve container hardening evidence

Current state: rootless Podman, non-root image user, bridge networking, and a
single mount are documented; runtime still adds `NET_RAW` and `NET_ADMIN`, and
initial builds are network-dependent.

Acceptance shape:

- document why each capability is required or remove it;
- evaluate seccomp/no-new-privileges options against real workflows;
- capture the package/source provenance model for initial builds;
- keep offline export/import as the supported transfer mechanism.

### 8. Reconcile historical security docs with the current audit pipeline

Current state: `auditctl` is the reproducible broad sweep, while older audit
and firewall documents remain as historical or reference material.

Acceptance shape:

- each older security document is labeled canonical, reference, or historical;
- commands that would change a host are either removed from historical docs or
  clearly marked as non-current;
- current audit evidence conventions point to generated local reports, not
  committed snapshots.

## Later

### 9. Explore an archiso build only after live validation

Current state: archiso appears in historical planning, but the live
Omarchy/Hyprland deployment is not yet fully validated.

Acceptance shape if started:

- a small proof-of-concept profile reproduces the package/dotfile split;
- solo and team flavors are explicitly scoped;
- persistence and update behavior are documented before any ISO is published.

### 10. Decide the future of the Rust GN harness experiment

Current state: `harness/` is experimental; implemented behavior is narrower
than its handbook and design docs.

Acceptance shape:

- either define one concrete operator use case and implement it incrementally,
  or mark the experiment paused/archived;
- design docs are updated so aspiration is not confused with behavior.

### 11. Define explicit handoff contracts with wider operator projects

Current state: C4, Lantern/ACLGuard, V3IL, and Azrael Security are separate
projects. NightForge docs mention contracts and planned handoffs, not bundled
features.

Acceptance shape if started:

- one handoff at a time is specified as data format, artifact, or interface;
- each contract names the owning repository on both sides;
- NightForge docs link the contract only after it exists.

## Out of scope for now

- Reviving TETHER as a headline platform or claiming the full two-stack design
  is implemented.
- Recreating the retired duplicate Langfuse or OpenTelemetry Collector here.
- Turning NightForge into a multi-user SaaS/control-plane service.
- Automatically applying root-level host hardening from the repository.
- Publishing live operator configuration, exact operator-specific key bindings,
  internal addresses, hostnames, engagement details, audit evidence, or loot.
- Bundling C4, Lantern/ACLGuard, V3IL, or Azrael Security functionality into
  this repository.

## Maintenance rules

- Update this roadmap in the same PR that closes or materially changes one of
  these items.
- Keep entries evidence-linked and scoped; remove items that become irrelevant
  instead of letting them fossilize.
- Use ADRs for durable decisions and the changelog for completed implementation
  history.
