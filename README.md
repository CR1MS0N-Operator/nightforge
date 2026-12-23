# NightForge

**The operator workstation. Security tooling and AI agents, in one inspectable environment.**

NightForge is CR1MS0N-Operator's workstation repository: an Omarchy-based
Arch Linux operator workstation with inspectable desktop configuration,
isolated rootless Podman toolchains, read-only host/repo security auditing
(`cmd/auditctl`), and local-agent provenance diffing (`cmd/local-agent-audit`).
The TETHER control-plane prototype (`cmd/harnessd`) is a legacy supporting
component. It is built for an Omarchy/Hyprland Arch Linux workstation, but the
repository is not yet a complete reproducible image of that workstation.

[Installation](docs/INSTALL.md) · [Architecture](ARCHITECTURE.md) · [Technical reference](docs/REFERENCE.md) · [CI](https://github.com/CR1MS0N-Operator/nightforge/actions)

## Current state

| Area | Verified state |
|------|----------------|
| Live desktop | Omarchy/Hyprland with the stock Omarchy shell |
| Legacy desktop | Niri, Matugen, Waybar, Rofi, satty, and swappy are retired or absent on the audited host |
| Dotfiles | GNU Stow packages exist, but live deployment is partial; do not run the all-or-nothing script blindly |
| Containers | `cmd/containerctl` exists and builds/exports/imports experimental `offsec-*` profiles; no images were present on the audited host |
| Auditing | `cmd/auditctl` (read-only host/repo audit state) and `cmd/local-agent-audit` (provenance diffing) ship in-repo; see `docs/security/AUDITCTL.md` |
| TETHER / harnessd (legacy) | Go control-plane prototype builds successfully; not currently deployed as a systemd user service on the audited host |
| CUE migration | Removed/absent from current `main`; older CUE/Niri migration material is historical |
| Repository model | Rolling; no versioned release promises |

> **Live state outranks documentation.** Commands and claims in this repository
> should be checked against the host before use. Point-in-time host snapshots
> and migration prompts are archived under `docs/archive/`.

## What is in the repository

- **Dotfiles** — GNU Stow packages for Ghostty, tmux, Neovim, Starship, zsh,
  operator-terminal, and assorted optional application configuration.
- **Hyprland/Omarchy overlays** — `dotfiles/hypr` and `dotfiles/omarchy-user`
  contain repo-owned examples/overlays, but the live `~/.config/hypr` and
  `~/.config/omarchy` directories are currently ordinary Omarchy-managed files,
  not stow-managed symlinks.
- **Container profiles** — isolated rootless Podman Containerfiles and the Go
  `cmd/containerctl` CLI for `toolbox`, `ad`, `re`, and `web` images.
- **Security auditing** — `cmd/auditctl` for read-only host/repo audit state
  and `cmd/local-agent-audit` for local-agent provenance diffing; documented
  in `docs/security/AUDITCTL.md`.
- **TETHER prototype (legacy)** — Go HTTP API on `127.0.0.1:9191` with an
  embedded static dashboard from `web/`; a supporting component, not the
  headline capability.
- **Harness pipeline scripts** — bash scripts under `scripts/harness/` for
  failure mining, proposals, gates, snapshots, token/cost rollups, and related
  evidence files under `data/` when generated.
- **Observability stack** — optional host-metrics Prometheus/Grafana stack in
  `10-layer-stack/observability-stack/`; trace/LLM observability is external to
  this repository.
- **Experimental/legacy projects** — Rust terminal and shell experiments plus
  older research/planning material. These are not the live desktop shell.

## Quick start

Review before applying anything. This is a single-operator workstation repo,
not a distribution installer.

```bash
git clone https://github.com/CR1MS0N-Operator/nightforge.git
cd nightforge

# Inspect the actual profile inputs first.
cat profiles/solo-operator.profile
cat manifests/base.pacman.txt manifests/solo.pacman.txt

# Preview package installation.
./install.sh --profile solo-operator --dry-run

# Preview dotfile deployment. This currently stows a fixed package list.
./scripts/apply-dotfiles.sh --dry-run
```

Do not apply the dotfile script on the current workstation without reading the
dry-run output first. Several packages target tools that are not installed,
several live configs exist as regular files, and the Hyprland/Omarchy overlay
files differ substantially from the live desktop configuration.

## TETHER control plane

```bash
go build ./cmd/harnessd/
./harnessd
```

Then open `http://127.0.0.1:9191` while the process is running. On the audited
host there is no `harnessd` process, no `harnessd.service` user unit, and no
listener on `127.0.0.1:9191`; manual execution is the verified path.

The served routes are the routes registered in `internal/api/routes.go`. There
is no served `/api/v1/routes`, `/api/v1/sessions`, `/api/v1/cost`, or `/metrics`
endpoint on the current router. See [docs/REFERENCE.md](docs/REFERENCE.md).

## Containers

The container command surface is implemented in Go:

```bash
./modules/container/scripts/container.sh build-all
./modules/container/scripts/container.sh run web
./modules/container/scripts/container.sh export web
```

Treat these profiles as **experimental**. The runtime currently mounts only the
selected work directory at `/work` — not the five operator directory roots —
and the images are not yet verified as part of a reproducible engagement
workflow. See [docs/CONTAINER.md](docs/CONTAINER.md) and Beads issue
`nightforge-4rh` for the hardening/reproducibility work.

## Repository layout

```text
cmd/                  Go CLIs/services: harnessd, containerctl, auditctl, token tools
internal/             TETHER API, collectors, config, audit implementation
web/                  embedded TETHER dashboard assets
scripts/              harness, recon, security, setup, maintenance, benchmark scripts
modules/container/    experimental rootless Podman profiles
dotfiles/             GNU Stow packages and optional overlays
profiles/             install.sh profile definitions
manifests/            package inputs plus stale inventory snapshots
10-layer-stack/       optional observability stack
docs/                 current documentation
docs/archive/         historical audits, snapshots, plans, and migration prompts
```

## Documentation map

- [Installation](docs/INSTALL.md) — what the installer actually does
- [Architecture](ARCHITECTURE.md) — current subsystems and boundaries
- [Technical reference](docs/REFERENCE.md) — TETHER API, data layout, containers, desktop facts
- [Workflows](docs/WORKFLOWS.md) — implemented versus missing operator workflows
- [Decisions](docs/DECISIONS.md) — active and superseded decisions
- [Troubleshooting](TROUBLESHOOTING.md) — desktop, dotfiles, containers, TETHER
- [Roadmap](docs/ROADMAP.md) — forward-looking work, not completion claims
- [Archive](docs/archive/) — historical evidence and superseded migration material

## Safety and scope

All tooling is for authorized security research and engagement work only.
Sensitive configuration and live operational details are intentionally excluded
from this repository.

MIT — see [LICENSE](LICENSE).
