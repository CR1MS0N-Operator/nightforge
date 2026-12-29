<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/banner-light.svg">
  <img src="assets/banner-light.svg" alt="NightForge — The operator workstation." width="1200">
</picture>

# NightForge

**The operator workstation. Security tooling and AI agents, in one reproducible environment.**

An [Omarchy](https://omarchy.org/)-based Arch Linux workstation overlay built to be minimal, performance-focused, hardened, and modular: version-controlled desktop configuration, default-deny rootless Podman capability packs, and read-only host/agent security auditing (`auditctl`, `local-agent-audit`, `audit-review`). All first-party Go tools use the Go standard library only.

`Arch Linux` `Omarchy` `Podman` `Go`

[Documentation](docs/README.md) · [Installation](docs/INSTALL.md) · [Architecture](ARCHITECTURE.md) · [Roadmap](ROADMAP.md) · [CI](https://github.com/CR1MS0N-Operator/nightforge/actions)

## The workstation

### 01 / An environment you can inspect

Desktop and terminal configuration live beside package manifests and deployment
profiles. Hyprland / Omarchy configuration is kept in `dotfiles/hypr` and
`dotfiles/omarchy-user`; use the [system configuration guide](docs/SYSTEM-CONFIGURATION.md)
to choose what you deploy.

[Dotfiles](dotfiles/) · [Deployment profiles](docs/PROFILES.md) · [Operator terminal](docs/OPERATOR-TERMINAL.md)

### 02 / Toolchains with boundaries

Rootless Podman profiles separate general tooling, web testing, reverse
engineering, and Active Directory work. Explicit mounts and image export/import
support isolated and offline engagement workflows.

[Container guide](docs/CONTAINER.md) · [Container quick reference](docs/CONTAINER-QUICKREF.md) · [Manifests](manifests/)

### 03 / A platform for the wider toolset

NightForge is the workstation substrate around the neighboring operator
projects: [C4](https://github.com/CR1MS0N-Operator/c4) for C2 lifecycle control,
`cr1ms0n-t3th3r` for ROE-enforced offsec agent execution,
[Lantern/ACLGuard](https://github.com/CR1MS0N-Operator/Lant3rn) for Active
Directory permission auditing, V3IL (private) for adversarial-validation
infrastructure, and [Azrael Security](https://azraelsecurity.vercel.app)
for the public research record. These integrations are contracts and handoffs
between separate projects, not features bundled into this repository.

### 04 / Audit before hardening

`auditctl` runs a reproducible, read-only host and repository security audit;
`local-agent-audit` adds deterministic local-agent provenance and baseline
diffing; `audit-review` provides deterministic small-model evidence review.
Declarative host hardening and performance profiles live under `system/` with an
operator runbook.

[Audit guide](docs/security/AUDITCTL.md) · [Host hardening](docs/security/HOST-HARDENING.md)

## Quick Start

NightForge targets an **Arch Linux / Omarchy workstation**. This is a
single-operator configuration repository, not a standalone Linux distribution.
Review the [installation guide](docs/INSTALL.md), [profiles](docs/PROFILES.md),
and manifests before applying host changes.

```bash
owner=CR1MS0N-Operator
host=https://github.com
git clone \
  "$host/$owner/nightforge"
cd nightforge

# Preview packages only.
./install.sh \
  --profile solo-operator \
  --dry-run
```

After reviewing the plan, follow the installation guide to install packages,
apply dotfiles, and optionally build containers. The installer does not deploy
dotfiles itself.

## Architecture Overview

| Layer | Role and guide |
|-------|----------------|
| Host Profile | Declarative OS hardening, sysctl, AppArmor, auditd, and Omarchy 4.6 performance config. [Host Profile](system/README.md) |
| Desktop | Shell, themes, and terminal dotfiles (workstation-only; agent harness dotfiles live in `cr1ms0n-dotfiles`). [Configuration](docs/SYSTEM-CONFIGURATION.md) |
| Capability Packs | Default-deny rootless Podman profiles (`toolbox`, `web`, `re`, `ad`). [Containers](docs/CONTAINER.md) |
| Security Audit | Reproducible read-only evidence (`auditctl`, `local-agent-audit`, `audit-review`). [Audit guide](docs/security/AUDITCTL.md) |

Legacy `cmd/harnessd` (TETHER) and the experimental Rust `harness/` (`gn`) crate were retired from NightForge per [ADR 0008](docs/adr/0008-retire-tether-and-harnessd.md); `cr1ms0n-t3th3r` is the single dedicated offsec harness project.

## Below the surface

- **[Domain glossary](CONTEXT.md)** — Canonical NightForge vocabulary and project boundaries.
- **[Documentation index](docs/README.md)** — the in-repo wiki: canonical docs, guides, ADRs, roadmap, diagrams, and historical-material labels.
- **[Architecture](ARCHITECTURE.md)** — Current system design, capability packs, host profile, and audit pipeline.
- **[Troubleshooting](TROUBLESHOOTING.md)** — Desktop, containers, terminal, theming, and network issues.
- **[Changelog](CHANGELOG.md)** — Change history; this repository follows a rolling model.
- **[Contributing](CONTRIBUTING.md)** — Development workflow and validation commands.
- **[Security policy](SECURITY.md)** — Reporting issues and repository security practices.

## In the wider system

Built by [CR1MS0N-Operator](https://github.com/CR1MS0N-Operator), alongside
[C4](https://github.com/CR1MS0N-Operator/c4) for infrastructure orchestration,
[Lantern/ACLGuard](https://github.com/CR1MS0N-Operator/Lant3rn) for
directory-permission auditing, [V3IL](https://github.com/CR1MS0N-Operator/V3IL)
for validation infrastructure, and [Azrael Security](https://azraelsecurity.vercel.app)
for the public analysis and research record.

---

<sub>Reproducible environments. Inspectable tooling. Evidence before changes.</sub>

For authorized security research and engagement work. Sensitive configuration
and live operational details are intentionally excluded. [MIT license](LICENSE).
