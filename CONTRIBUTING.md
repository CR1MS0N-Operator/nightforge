# Contributing — NightForge

## Scope

NightForge is an operator-workstation repository intended for adopters to run
in their own environments: desktop environment (Hyprland/Omarchy dotfiles),
Podman container profiles, the `harnessd` monitoring dashboard, and the
observability stack (`10-layer-stack/observability-stack/`). Keep changes
conservative, evidence-based, and scoped to what the task asks for.

## Prerequisites

- Go 1.26+ (`go.mod` declares `go 1.26.5`; the harness depends only on
  `go-chi/chi/v5` + stdlib)
- `bash`, `git`
- Optional: `podman` (container profiles), `stow` (dotfile deployment),
  `docker` + `docker compose` (observability stack)

## Build & Run (harnessd)

```bash
go build ./cmd/harnessd/
go vet ./...
./harnessd                # serves http://127.0.0.1:9191
```

The first run generates `~/.config/tether/dashboard-token` (mode `0600`).
Verify with user `operator`; omitting the password makes curl prompt for the
token rather than exposing it in the command line:

```bash
curl --digest -u operator http://127.0.0.1:9191/api/v1/health
```

The daemon runs as a systemd user service on the workstation
(`~/.config/systemd/user/harnessd.service`, deployed outside this repo).

## Shell / Script Work

- Run `shellcheck` on any changed `.sh` (optional local check; CI runs `bash -n`)
- Run `bash -n` for syntax verification
- Keep scripts self-contained; prefer stdlib tooling over new dependencies

## Documentation Conventions

- Start with the [documentation index](docs/README.md); it defines canonical,
  current, legacy, and historical material.
- Significant architectural decisions belong in `docs/adr/`; keep
  `docs/DECISIONS.md` as the older narrative log.
- Forward-looking work belongs in the root `ROADMAP.md`, scoped to what this
  repository can own.
- **Plans** live in `docs/plans/<slug>.md` (approved implementation plans)
- **Solutions** live in `docs/solutions/<category>/<slug>.md` and
  cross-reference their plan
- Update `README.md` / `ARCHITECTURE.md` whenever structure changes; docs
  must match actual code and config
- Follow the public-repository OPSEC policy: no secrets, live hostnames,
  internal addresses, engagement details, or exact operator-specific key
  bindings in docs
- The universal template at
  `$HOME/Documents/ai-lab-vault/50-Exports/templates/repo-docs-template.md`
  is guidance only — keep docs project-specific and concise, no boilerplate

## Commits

- Conventional Commits (`feat`, `fix`, `docs`, `chore`, `ci`, …) — see `git log`
- Micro-commits: one logical change per commit, meaningful messages
- Stage **only your own files**. Never stage or modify these operator-owned
  paths: `data/` (telemetry), `dotfiles/omarchy/` (deploy state),
  `docs/plans/`, `harnessd.bak`
- No push without explicit approval

## Constraints

- Do not modify application behavior or source logic during docs-only passes
- Do not touch generated telemetry or deployment data
- If a requested cleanup risks deleting user work, stop and report it
