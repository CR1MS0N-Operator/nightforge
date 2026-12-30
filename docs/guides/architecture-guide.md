# NightForge architecture guide

This guide explains how the pieces fit together. It complements the concise
[architecture overview](../../ARCHITECTURE.md): the overview is the canonical
statement of current design, while this guide adds context, diagrams, and
operational interpretation.

The repository is public and documents a single-operator workstation. It is
not a distribution, a multi-tenant control plane, or a bundle of the wider
operator projects.

## System context

![NightForge system context](../assets/workstation-context.svg)

NightForge sits between three kinds of external context:

1. **Upstream inputs** — Arch packages, Omarchy, language toolchains, container
   base images, and security-tool sources.
2. **Local operator surfaces** — the Arch/Hyprland desktop, rootless Podman,
   engagement directories, and local audit evidence.
3. **Separate operator projects** — C4, Lantern/ACLGuard, V3IL, and Azrael
   Security. NightForge can be the workstation substrate for work involving
   them, but their services and release artifacts are not bundled here.

Tracing infrastructure, including the canonical Langfuse endpoint, is
operated outside this repository; no metrics or tracing stack is bundled here.

## Repository topology

![NightForge repository map](../assets/repository-map.svg)

| Surface | Runtime role | Important boundary |
|---|---|---|
| `install.sh`, `profiles/`, `manifests/` | Select and install host packages; create standard directories | Does not deploy dotfiles |
| `dotfiles/`, `scripts/apply-dotfiles.sh` | Deploy user configuration through GNU Stow | User config only; no system root-level changes |
| `scripts/engagement/` | Create and activate engagement workspaces | Writes under home-directory roots, not the repo |
| `modules/container/`, `cmd/containerctl/` | Build, run, export, import rootless Podman profiles | One explicit `/work` mount at runtime |
| `cmd/auditctl/`, `cmd/local-agent-audit/`, `internal/audit/` | Produce reproducible host/repository audit evidence | Read-only, non-root, owner-only output |
| `system/hardening/` | Store reviewed hardening inputs | Nothing applies automatically |
| `cmd/theme-adapter/`, `cmd/rotation-policy/`, `cmd/infinitary-theme-sync/`, `internal/themeadapter/` | Run opt-in theme adapters and Wallpaper Reel rotation policy | Local user configuration only; edits only declared destinations |

## Primary data and control flows

### Install and configuration flow

```text
profiles/*.profile
  -> manifests/*.pacman.txt
  -> install.sh
  -> pacman packages + standard directories + NIGHTFORGE_ROOT symlink

dotfiles/* packages
  -> scripts/apply-dotfiles.sh (GNU Stow, no tree folding)
  -> $HOME user configuration
```

The separation is intentional. Package installation is a host-changing package
operation; dotfile deployment is a user-configuration operation with its own
preview and collision-backup behavior.

### Engagement workflow flow

![Engagement dataflow](../assets/engagement-dataflow.svg)

The engagement scripts establish a stable directory contract. The operator then
chooses a container profile for tool execution. The container sees only the
selected caller directory as `/work`; sensitive roots outside that directory
remain unavailable to the container unless the operator explicitly changes the
runtime behavior in a future code change.

### Container build and runtime flow

```text
Containerfiles + manifests
  -> podman build --network=host
  -> localhost/offsec-{toolbox,web,re,ad}:0.1.0 and date tags
  -> optional docker-archive export/import

selected caller directory
  -> podman run ... --volume <dir>:/work:z
  -> non-root operator shell in rootless container
```

Initial builds are network-dependent because they pull operating-system
packages, Python packages, Go-built tools, and GitHub sources. Export/import is
the supported offline-transfer path after a build exists.

Runtime uses bridge networking, runs as the image's non-root `operator` user,
and adds only `NET_RAW` and `NET_ADMIN`. Those capabilities are still
security-relevant; they are not a claim of full network isolation.

### Audit evidence flow

```text
auditctl / local-agent-audit
  -> deterministic non-root checks
  -> timestamped JSON + Markdown evidence
  -> latest.json/latest.md convenience copies
  -> optional baseline diff + provenance.json
  -> reviewer report only after evidence publication
```

The output directory is outside the repository by default. Secret findings
contain rule names, locations, and line numbers, never secret values. Root-only
inspection commands are listed for the operator but not executed.

## Trust boundaries

| Boundary | Current posture | Residual risk |
|---|---|---|
| Public repository | Docs and code are public; operational evidence is excluded | Historical docs may contain stale operational detail and need continued cleanup |
| Host installation | Explicit operator command; dry-run supported | Arch rolling upgrades can change behavior outside repo control |
| Dotfile deployment | User-level GNU Stow with collision backups | Live applications can overwrite symlinks or generate local state |
| Container build | Rootless Podman build with host networking | Supply-chain and network exposure during initial build |
| Container runtime | Non-root image user, explicit `/work` mount, bridge network | `NET_RAW`/`NET_ADMIN`; no automatic five-root contract; no `--userns=keep-id` |
| Audit | Non-root, read-only, secret values redacted | Reports name sensitive file locations and must remain owner-only |
| Host hardening | Reviewed config inputs and manual commands | Root-level mistakes can break access; rollback belongs in operator runbook |

## Current subsystem status

| Subsystem | Status | Notes |
|---|---|---|
| Installer and profiles | Implemented | Three profiles; container packages optional |
| Dotfile deployment | Implemented | Live Omarchy smoke validation remains a roadmap item |
| Engagement workflow | Implemented | Directory contract and tmux layouts exist |
| Container profiles | Implemented with known gaps | Build/run/export/import exist; runtime contract is intentionally documented as narrower than older docs implied |
| auditctl/local-agent audit | Implemented | Reproducible evidence, provenance, baseline diffing |
| Host-hardening inputs | Implemented as inputs | Manual application only |
| Theme tooling | Implemented | Opt-in adapter registry, rotation policy, and Infinitary sync hook |
| Wider-project integrations | Boundary contracts/planned handoffs | Not bundled NightForge functionality |

## Retired components

The TETHER dashboard (`cmd/harnessd`, `internal/api`, embedded frontend),
pipeline scripts (`scripts/harness/`, `cmd/token-rollup/`), the experimental
Rust `harness/` crate, and the historical `10-layer-stack/` observability stack
were removed from NightForge per
[ADR 0008](../adr/0008-retire-tether-and-harnessd.md). Historical design
material lives in the private operator vault and is not current repository
behavior. `cr1ms0n-t3th3r` is the separate harness project.

## Known gaps and design tensions

1. **Live desktop validation** — Hyprland/Omarchy config is statically checked,
   but a documented live-session smoke test is still needed.
2. **Container workspace contract** — the current one-directory `/work` mount
   is safer and simpler, but less ergonomic than the five-root workstation
   contract. A future decision should either implement broader mounts or keep
   the narrow boundary deliberately.
3. **User-namespace mapping** — the CLI does not pass `--userns=keep-id`; file
   ownership ergonomics and isolation trade-offs need a dedicated design.
4. **Documentation corpus cleanup** — older inventory/snapshot documents are
   historical evidence, not current truth, and should continue to be labeled
   or sanitized.
5. **Offline repeatability** — export/import moves built images, but initial
   builds still depend on live upstream package and source availability.

## How to change the architecture safely

1. Make the behavioral change in code or executable config first, or explicitly
   mark a proposal as design-only.
2. Update the canonical doc for the subsystem in the same review.
3. Update this guide when boundaries, trust posture, or dataflow changes.
4. Add an ADR when the change is a significant decision rather than routine
   implementation.
5. Keep roadmap entries scoped to work this repository can own.
6. Never document planned integrations as if they already exist.
