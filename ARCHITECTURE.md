# NightForge Architecture

This document describes the current tracked architecture as of the 2026-12-06
documentation truth pass. NightForge is transitional: the live workstation is
Omarchy/Hyprland, while several repository subsystems remain experimental or
only partially deployed.

Active areas:

1. **Desktop configuration** — Omarchy/Hyprland plus repo-owned overlays
2. **Dotfiles** — GNU Stow packages, currently partial live coverage
3. **TETHER (legacy)** — Go control-plane prototype on `127.0.0.1:9191`; supporting component
4. **Harness pipelines** — bash scripts and generated evidence under `data/`
5. **Container profiles** — isolated rootless Podman toolchains managed by `cmd/containerctl`
6. **Observability** — optional host-metrics compose stack; trace/LLM telemetry external
7. **Security auditing** — `cmd/auditctl` read-only host/repo auditing; `cmd/local-agent-audit` provenance diffing (`docs/security/AUDITCTL.md`)

---

## 1. Desktop configuration

### Verified live state

| Component | Audited workstation state |
|-----------|---------------------------|
| Compositor | Hyprland through Omarchy |
| Shell/bar | Stock Omarchy shell: `quickshell -n -p /usr/share/omarchy/shell` |
| Terminal | Ghostty |
| Login shell | `/usr/bin/bash`; `zsh` is not installed |
| Screenshots | Omarchy capture tools (`omarchy-capture-screenshot` / `omasnap`) |
| Absent legacy tools | Niri, Waybar, Matugen, Rofi, satty, swappy |

The live `~/.config/hypr` and `~/.config/omarchy` directories are ordinary
Omarchy-managed configuration directories, not symlinks into this repository.
The repo-owned overlays in `dotfiles/hypr` and `dotfiles/omarchy-user` differ
substantially from live state. They should be treated as candidate configuration
until an operator intentionally reconciles and deploys them.

`dotfiles/hypr/.config/hypr/windowrules.lua` exists in the repository but has no
live counterpart; live-only files include `windows.lua`, `hyprsunset.conf`,
`xdph.conf`, monitor backups, and Omarchy-generated state. Do not infer the live
desktop solely from the tracked overlay.

### Custom shell experiments

`services/`, parts of `modules/`, `shell/`, and `harness/` contain experimental
or historical custom shell/terminal work. None of that code is the running
desktop shell. The live shell is Omarchy's packaged shell.

---

## 2. Dotfiles

`scripts/apply-dotfiles.sh` is the canonical deployment entrypoint. In current
`main` it still uses a fixed package list, but it now uses `--no-folding` and
backs up colliding managed regular files before restowing. That reduces the
blast radius but does not provide case-by-case selection; the operator
direction remains a selector and eventually an interactive TUI/GUI wizard.

Measured live coverage is partial:

- Mostly repo-linked: Neovim, parts of Ghostty, parts of tmux, `.zshrc` /
  `.zprofile` symlinks, and the top-level Starship config.
- Regular non-repo files: the main Ghostty config, btop, fontconfig, GTK,
  kitty, mako, qt6ct, satty, swaylock, swayosd, and parts of tmux/zsh.
- Entirely absent live: operator-terminal, systemd user units, wallpaper
  scripts, ssh-agent units, rofi, fuzzel, fish, gtklock, opencode, and the
  repo-owned Hyprland/Omarchy overlay files.

Several packages target tools that are not installed on the audited host. See
`docs/PROFILES.md`, `docs/INSTALL.md`, and Beads issue `nightforge-5to` before
changing the package set.

---

## 3. TETHER control plane (legacy)

### Process/deployment reality

The Go service exists and builds, but on the audited workstation:

- no `harnessd` process is running,
- no `harnessd.service` user unit exists,
- nothing listens on `127.0.0.1:9191`.

Run it manually:

```bash
go build ./cmd/harnessd/
./harnessd
```

### Served implementation

| Component | Actual location | Notes |
|-----------|----------------|-------|
| Entry point | `cmd/harnessd/main.go` | Loads config and creates `internal/api.NewRouter()` |
| Router | `internal/api/routes.go` | chi router, API, SSE, static files |
| Handlers | `internal/api/handlers.go`, `notifications.go` | Served API handlers |
| Collectors | `internal/collector/` | Health, services, ports, tasks, usage, layers, history, discovery |
| Config | `internal/config/` | listen address, data paths, port validation |
| Embedded assets | root `embed.go` + `web/` | actually served frontend |
| Legacy handlers | `internal/handler/` | not wired into `cmd/harnessd` |
| Legacy server | `internal/server/` | not used by the current binary |

`cmd/harnessd/frontend/index.html` is legacy/orphaned. The served frontend is
the embedded `web/` tree.

### Registered API surface

`internal/api/routes.go` registers:

```text
GET    /api/v1/health
GET    /api/v1/services
GET    /api/v1/ports
GET    /api/v1/tasks
GET    /api/v1/analysis
GET    /api/v1/logs
GET    /api/v1/usage
GET    /api/v1/layers
GET    /api/v1/layers/l4/failures
GET    /api/v1/layers/l5/proposals
GET    /api/v1/layers/l6/gates
GET    /api/v1/layers/l7/snapshots
GET    /api/v1/alerts
GET    /api/v1/history
GET    /api/v1/discovery
GET    /api/v1/config
GET    /api/v1/notifications
POST   /api/v1/notifications/read
DELETE /api/v1/notifications
GET    /api/v1/events
```

Not registered on the served router:

```text
/api/v1/routes
/api/v1/sessions
/api/v1/cost
/api/v1/snapshots
/metrics
```

Files under `internal/handler/` for some of those names are legacy/orphaned
unless a binary intentionally wires them in the future.

### Data flow

```text
scripts/harness/*.sh
    │ write generated evidence
    ▼
data/{failures,proposals,gates,snapshots,tokens,cost,history}/
    │ read by collectors/handlers when present
    ▼
internal/collector + internal/api
    │ JSON/SSE
    ▼
embedded web/ dashboard
```

`data/` is generated state, not source. Do not edit or stage it.

---

## 4. Harness pipeline

Scripts under `scripts/harness/` implement pieces of the layer pipeline:
failure mining, proposal generation, validation gates, snapshots/rollback,
token tracking, and session-cost parsing. They are operational scripts, not a
claim that the full self-improving 10-layer design is implemented.

Inspect scripts before running them; some predate current repository paths,
live routing decisions, or host layout.

---

## 5. Container profiles

The container system is active-but-experimental:

- `cmd/containerctl` implements `build`, `build-all`, `run`, `export`,
  `import`, `list`, and `clean`.
- `modules/container/scripts/container.sh` is a wrapper around that Go CLI.
- Profiles are `toolbox`, `ad`, `re`, and `web`.
- Images are tagged `localhost/offsec-<profile>:0.1.0` plus a date tag.
- No `offsec-*` images were present on the audited host.

Runtime reality:

- `run` mounts one selected work directory at `/work` (default: caller cwd or
  `WORK_DIR`).
- It does **not** automatically mount `~/engage`, `~/loot`, `~/notes`,
  `~/exploitdev`, or `~/projects`.
- It does **not** pass `--userns=keep-id`.
- It currently adds `NET_RAW` and `NET_ADMIN` broadly.
- The bridge network provides outbound NAT; “isolated” must not be read as
  no-network or strong containment.

Hardening and reproducibility work is tracked in Beads issue `nightforge-4rh`.

---

## 6. Observability

`10-layer-stack/observability-stack/` provides optional host metrics through
Docker Compose: Prometheus, Grafana, and node-exporter. It is operator-started
and requires a local `.env`; it is not part of desktop autostart.

Trace/LLM observability is external to this repository. Do not pin ephemeral
live service locations as permanent truth; use dated measurements or runtime
resolution.

---

## 7. Historical/retired areas

The following are historical or absent from current `main` unless explicitly
revived:

- Niri/Matugen custom desktop pipeline
- CUE/Niri migration tooling
- Waybar migration decision
- Zellij workflows
- custom Quickshell shell as the live shell
- legacy `scripts/deploy.sh`

Point-in-time evidence and migration prompts are archived under
`docs/archive/`.

---

## Known issues

1. Live dotfile coverage is partial and the fixed stow list is broader than
   the installed toolset.
2. `dotfiles/hypr` and `dotfiles/omarchy-user` differ substantially from live
   Omarchy-managed configuration.
3. Container profiles need hardening, reproducibility controls, and verified
   image builds before operational reliance.
4. `internal/handler/`, `internal/server/`, and `cmd/harnessd/frontend/` are
   legacy/orphaned relative to the served TETHER implementation.
5. Package inventory manifests are stale snapshots, not current host truth.
6. Engagement/tmux workflows referenced by aliases are missing; see Beads
   issue `nightforge-1ao`.

## Design decisions

See [docs/DECISIONS.md](docs/DECISIONS.md). Historical decisions remain useful
only when read with their dates and current status.
