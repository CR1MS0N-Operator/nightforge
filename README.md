<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="assets/banner-light.svg">
  <img src="assets/banner-light.svg" alt="NightForge — The operator workstation." width="1200">
</picture>

# NightForge

**The operator workstation. Security tooling and AI agents, in one reproducible environment.**

An [Omarchy](https://omarchy.org/)-based Arch Linux workstation bringing
version-controlled desktop configuration, rootless Podman toolchains,
reproducible security auditing, and the surrounding operator projects together.
Built for operators who want to inspect, repeat, and validate their security
workflows.

`Arch Linux` `Omarchy` `Podman` `Go` `Rust`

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
[Lantern/ACLGuard](https://github.com/CR1MS0N-Operator/Lant3rn) for Active
Directory permission auditing, [V3IL](https://github.com/CR1MS0N-Operator/V3IL)
for adversarial-validation infrastructure, and [Azrael Security](https://azraelsecurity.vercel.app)
for the public research record. These integrations are contracts and planned
handoffs between separate projects, not features bundled into this repository.

### 04 / Audit before hardening

`auditctl` runs a reproducible, read-only host and repository security audit;
`local-agent-audit` adds deterministic local-agent provenance and baseline
diffing. Approved host-hardening inputs live in `system/hardening/` with an
operator runbook.

[Audit guide](docs/security/AUDITCTL.md) · [Host hardening](docs/security/HOST-HARDENING.md)

## Quick Start

NightForge targets an **Arch Linux / Omarchy workstation**. It is a
configuration repository an operator can adopt in their own environment, not
a standalone Linux distribution or multi-tenant service. Review the
[installation guide](docs/INSTALL.md), [profiles](docs/PROFILES.md), and
manifests before applying host changes.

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

### Existing harnessd dashboard

The repository still contains the Go `harnessd` dashboard and harness scripts.
They are documented here because the code is present, but TETHER is a legacy
supporting component rather than one of NightForge's headline projects. To
build the dashboard separately, use a Go toolchain compatible with
[go.mod](go.mod):

```bash
go build ./cmd/harnessd/
./harnessd
```

Open `http://127.0.0.1:9191` in a browser and sign in as user `operator`
with the generated token in `~/.config/tether/dashboard-token` (created on
first start, mode `0600`). For a terminal check, use `curl --digest -u operator` so
curl prompts instead of placing the token on its command line. See
[configuration](internal/config/config.go) for defaults and the JSON
configuration file, and the [API and data reference](docs/REFERENCE.md#api)
for the served routes. Host telemetry depends on workstation services and
local data; a build alone does not provision them.

## Architecture Overview

| Layer | Role and guide |
|-------|----------------|
| Desktop | Shell, themes, and terminal. [Configuration](docs/SYSTEM-CONFIGURATION.md) |
| Toolchains | Rootless tooling. [Containers](docs/CONTAINER.md) |
| Existing harnessd | Legacy dashboard and pipeline evidence. [Reference](docs/REFERENCE.md) |
| Security audit | Reproducible evidence and hardening. [Audit guide](docs/security/AUDITCTL.md) |
| Host metrics | Prometheus and Grafana. [Stack guide](10-layer-stack/README.md) |

The host-metrics stack is optional and is not started automatically. Trace/LLM
observability runs outside this repository; the retired duplicate Langfuse and
OTel services are not part of the current stack.

## Below the surface

- **[Documentation index](docs/README.md)** — the in-repo wiki: canonical docs, guides, ADRs, roadmap, diagrams, and historical-material labels.
- **[Technical reference](docs/REFERENCE.md)** — harnessd API, data layout, pipelines, container behavior, and historical benchmarks.
- **[Architecture](ARCHITECTURE.md)** — Current system design, including legacy and experimental components clearly marked.
- **[Troubleshooting](TROUBLESHOOTING.md)** — Desktop, containers, terminal, theming, and network issues.
- **[Changelog](CHANGELOG.md)** — Change history; this repository follows a rolling model.
- **[Contributing](CONTRIBUTING.md)** — Development workflow and validation commands.
- **[Security policy](SECURITY.md)** — Reporting issues, repository security practices, and the [threat model](docs/security/THREAT-MODEL.md).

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
