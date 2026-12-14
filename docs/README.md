# NightForge documentation

Start here. This index is the in-repository wiki: it maps the documentation,
identifies the canonical source for each topic, and separates current operating
truth from legacy design notes and point-in-time evidence.

Last reviewed against `main`: 2026-12-13.

## Choose the right path

| If you are... | Start with | Then use |
|---|---|---|
| Evaluating or installing NightForge | [Repository overview](../README.md) and [Installation](INSTALL.md) | [Profiles](PROFILES.md), [System configuration](SYSTEM-CONFIGURATION.md) |
| Operating the workstation | [Operator runbook](guides/operator-runbook.md) | [Workflows](WORKFLOWS.md), [Container quick reference](CONTAINER-QUICKREF.md), [Troubleshooting](../TROUBLESHOOTING.md) |
| Understanding the system | [Architecture overview](../ARCHITECTURE.md) | [Architecture guide](guides/architecture-guide.md), [Technical reference](REFERENCE.md) |
| Auditing or hardening a host | [auditctl guide](security/AUDITCTL.md) | [Host hardening runbook](security/HOST-HARDENING.md), [Security policy](../SECURITY.md) |
| Changing the repository | [Contributing](../CONTRIBUTING.md) | [Decision records](adr/README.md), [Roadmap](../ROADMAP.md) |
| Recording a demo | [Demo plan](DEMO-PLAN.md) | [Screenshot system](SCREENSHOT-SYSTEM.md), [Operator runbook](guides/operator-runbook.md) |

## Documentation principles

1. **Code and executable configuration are runtime truth.** Docs explain and
   navigate them; they do not replace them. When prose and code disagree,
   either the code is changed deliberately or the prose is corrected.
2. **Implemented, experimental, legacy, and historical material are labeled.**
   A design table is not evidence that a feature exists.
3. **This is a public repository.** Do not publish secrets, live hostnames,
   internal addresses, engagement details, or exact operator-specific key
   bindings. Use placeholders, example domains, or documentation-only IP ranges.
4. **Generated evidence stays out of git.** Audit output, telemetry, loot, and
   engagement artifacts are owner-only local data.
5. **Every durable decision gets a home.** Use an ADR for a significant new
   decision, keep [docs/DECISIONS.md](DECISIONS.md) as the older narrative log,
   and keep the [roadmap](../ROADMAP.md) scoped to work this repository can own.

## Canonical documentation map

Status meanings:

- **Canonical** — current source of truth for the topic.
- **Current** — useful and accurate, but subordinate to a canonical source.
- **Legacy** — documents code that still exists but is not a current headline
  direction.
- **Historical** — point-in-time evidence or planning material; do not use it
  as current installation or runtime truth.

### Overview and direction

| Document | Status | Use |
|---|---|---|
| [README](../README.md) | Canonical | Project positioning, quick start, subsystem summary |
| [Architecture overview](../ARCHITECTURE.md) | Canonical | Current system design and explicit legacy/experimental boundaries |
| [Architecture guide](guides/architecture-guide.md) | Current | Narrative deep dive with diagrams and trust boundaries |
| [Roadmap](../ROADMAP.md) | Canonical | Scoped forward work grounded in current repository state |
| [Decision records](adr/README.md) | Canonical | Structured significant decisions |
| [Decision log](DECISIONS.md) | Historical + current notes | Older narrative decision log; superseded items are marked there |
| [Changelog](../CHANGELOG.md) | Historical | What changed, in reverse chronological order |

### Install, configure, and operate

| Document | Status | Use |
|---|---|---|
| [Installation](INSTALL.md) | Canonical | Package/profile installation and post-install order |
| [Profiles](PROFILES.md) | Canonical | Workstation persona definitions |
| [System configuration](SYSTEM-CONFIGURATION.md) | Canonical | What the repository ships and where it deploys |
| [Operator runbook](guides/operator-runbook.md) | Current | Task-oriented day-to-day operating procedure |
| [Workflows](WORKFLOWS.md) | Current | Directory contract, tmux sessions, editor workflow |
| [Engagement scripts](../scripts/engagement/README.md) | Canonical | Engagement creation and activation behavior |
| [Operator terminal](OPERATOR-TERMINAL.md) | Current | Terminal startup module framework |
| [Keybindings](KEYBINDS.md) | Canonical | OPSEC-safe keybinding policy and live reference command |
| [Troubleshooting](../TROUBLESHOOTING.md) | Current | Symptom-driven fixes for owned desktop pieces |

### Containers and reconnaissance

| Document | Status | Use |
|---|---|---|
| [Container architecture](CONTAINER.md) | Canonical | Profile design, build/run/export model, runtime boundary |
| [Container quick reference](CONTAINER-QUICKREF.md) | Current | Common commands |
| [Container module README](../modules/container/README.md) | Current | Module-local summary |
| [OSINT workflow](OSINT-WORKFLOW.md) | Current | Reconnaissance pipeline entry points and scope notes |
| [API setup](API-SETUP.md) | Current optional reference | External API-key setup for tools that need it; keys never enter git |
| [Container network security](security/container-network-security.md) | Current reference | Host firewall considerations for container/VM networks |

### Security audit and hardening

| Document | Status | Use |
|---|---|---|
| [Security policy](../SECURITY.md) | Canonical | Public-repository OPSEC policy, reporting, network posture |
| [auditctl guide](security/AUDITCTL.md) | Canonical | Reproducible read-only host/repository audit and local-agent wrapper |
| [Host hardening](security/HOST-HARDENING.md) | Canonical operator runbook | Owner-approved root-level hardening inputs; never auto-applied |
| [Security baseline](security-baseline.md) | Historical/reference | Earlier host firewall baseline; verify against current hardening docs before use |
| [Workstation audit](99-workstation-audit.md) | Historical | Early workstation audit and taxonomy |
| [Host audit](HOST-AUDIT.md) | Historical | Earlier host audit evidence and recommendations |

### harnessd, observability, and experimental systems

| Document | Status | Use |
|---|---|---|
| [Technical reference](REFERENCE.md) | Canonical reference | Served harnessd API, data layout, pipeline scripts, desktop stack details |
| [harnessd architecture section](../ARCHITECTURE.md#4-supporting-component-harnessdtether-dashboard) | Legacy | Operational truth for the dashboard code that remains |
| [10-layer stack README](../10-layer-stack/README.md) | Current | Optional host-metrics stack and its boundaries |
| [Harness handbook](../harness/handbook.md) | Experimental | Rust GN harness ideas; not a statement of implemented behavior |
| [Harness architecture](../harness/docs/understand/architecture.md) | Experimental | Design context for the Rust harness |

### Media, inventory, and point-in-time evidence

| Document | Status | Use |
|---|---|---|
| [Demo plan](DEMO-PLAN.md) | Current | Public-safe workstation demo shot list |
| [Screenshot system](SCREENSHOT-SYSTEM.md) | Current | Capture/redaction workflow without publishing operator-specific bindings |
| [Performance optimization](performance-optimization.md) | Historical/reference | Earlier host measurements and optional tuning ideas |
| [System snapshot history](system-snapshot.md) | Historical | Point-in-time host state; not current truth |
| [Tools inventory](tools-inventory.md) | Historical | Point-in-time installed-tool inventory; not a reproducible manifest |
| `docs/state_snapshot_*.txt` | Historical | Raw point-in-time snapshots |
| [Cleanup candidates](CLEANUP-CANDIDATES.md) | Working audit | Stale-path inventory and recommended cleanup actions |
| `docs/migration-prompts/` | Historical | S226 migration planning prompts |
| [Archived pre-consolidation roadmap](archive/ROADMAP-2026-12-13.md) | Historical | Earlier phase-based roadmap preserved for context |
| `docs/archive/` | Historical templates | Sanitized handoff templates and archived point-in-time documents |

## Repository surface map

| Area | What it owns | Start here |
|---|---|---|
| `install.sh`, `profiles/`, `manifests/` | Package installation and standard directory creation | [Installation](INSTALL.md) |
| `dotfiles/`, `scripts/apply-dotfiles.sh` | GNU Stow-deployed user configuration | [System configuration](SYSTEM-CONFIGURATION.md) |
| `scripts/engagement/`, `scripts/tmux-*.sh` | Engagement directories and workspaces | [Workflows](WORKFLOWS.md) |
| `modules/container/`, `cmd/containerctl/` | Rootless Podman profiles | [Container architecture](CONTAINER.md) |
| `cmd/auditctl/`, `cmd/local-agent-audit/`, `internal/audit/` | Reproducible audit evidence | [auditctl guide](security/AUDITCTL.md) |
| `system/hardening/` | Reviewed host-hardening inputs | [Host hardening](security/HOST-HARDENING.md) |
| `cmd/harnessd/`, `internal/api/`, `internal/collector/`, `web/` | Legacy supporting dashboard | [Technical reference](REFERENCE.md) |
| `10-layer-stack/observability-stack/` | Optional loopback host metrics | [Stack README](../10-layer-stack/README.md) |
| `harness/` | Experimental Rust GN harness | [Architecture guide](guides/architecture-guide.md#experimental-and-legacy-components) |

## Diagrams

| Diagram | Shows |
|---|---|
| [Current architecture](../assets/nightforge-architecture.svg) | High-level current subsystem layout |
| [System context](assets/workstation-context.svg) | NightForge's boundary with wider operator projects and external services |
| [Repository map](assets/repository-map.svg) | How repository areas connect to runtime surfaces |
| [Engagement dataflow](assets/engagement-dataflow.svg) | How engagement workspaces, containers, evidence, and audit output interact |

## Authoring and review checklist

Before merging documentation changes:

1. Verify factual claims against the referenced source file or command.
2. Label legacy, experimental, and historical material explicitly.
3. Keep operator-specific details out of the public repo; use placeholders or
   documentation-only examples.
4. Update this index when adding, moving, or reclassifying a document.
5. Update the [roadmap](../ROADMAP.md) when closing or opening roadmap work.
6. Add or amend an ADR when the change records a significant architectural
   decision.
7. Run whitespace and repository health checks:

   ```bash
   git diff --check
   go vet ./...
   go build ./cmd/harnessd/
   ```

For behavior changes, follow [CONTRIBUTING](../CONTRIBUTING.md) and keep docs
in the same review as the code they describe.
