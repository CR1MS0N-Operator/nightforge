# NightForge Technical Reference

Operational detail for the current tracked implementation. This reference was
corrected during the 2026-12-06 documentation truth pass; live measurements
still outrank this document.

## TETHER control plane

TETHER is a Go service. `cmd/harnessd/main.go` loads configuration, creates
`internal/api.NewRouter()`, and serves the embedded `web/` tree through the
root `embed.go`.

| Component | Location |
|-----------|----------|
| Entry point | `cmd/harnessd/main.go` |
| Router | `internal/api/routes.go` |
| Served handlers | `internal/api/handlers.go`, `internal/api/notifications.go` |
| Collectors | `internal/collector/` |
| Config | `internal/config/` |
| Served frontend | `web/` embedded by root `embed.go` |
| Legacy/orphaned code | `internal/handler/`, `internal/server/`, `cmd/harnessd/frontend/` |

Build and run manually:

```bash
go build ./cmd/harnessd/
./harnessd
```

On the audited workstation there is no `harnessd` user service, process, or
listener. Do not document `systemctl --user status harnessd` as a current path
unless a unit is actually installed.

### API routes actually registered

| Endpoint | Returns |
|----------|---------|
| `GET /api/v1/health` | Latest host health snapshot |
| `GET /api/v1/services` | Discovered services/agents |
| `GET /api/v1/ports` | Listening TCP ports |
| `GET /api/v1/tasks` | Known agent tasks |
| `GET /api/v1/analysis` | Failure/proposal analysis |
| `GET /api/v1/logs` | Recent harness logs |
| `GET /api/v1/usage` | Token usage and cost rollup |
| `GET /api/v1/layers` | Harness layer status |
| `GET /api/v1/layers/l4/failures` | Mined failure sessions |
| `GET /api/v1/layers/l5/proposals` | Proposal engine output |
| `GET /api/v1/layers/l6/gates` | Validation gate state |
| `GET /api/v1/layers/l7/snapshots` | Versioned snapshots |
| `GET /api/v1/alerts` | Alerts |
| `GET /api/v1/history` | Health history |
| `GET /api/v1/discovery` | Discovery state |
| `GET /api/v1/config` | Effective config |
| `GET /api/v1/notifications` | Notifications |
| `POST /api/v1/notifications/read` | Mark notifications read |
| `DELETE /api/v1/notifications` | Clear notifications |
| `GET /api/v1/events` | Server-sent events |

Not registered on the served router:

```text
/api/v1/routes
/api/v1/sessions
/api/v1/cost
/api/v1/snapshots
/metrics
```

Handlers with some of those names under `internal/handler/` belong to legacy or
alternative wiring and are not served by `cmd/harnessd` today.

### Data layout

Pipeline outputs resolve under `NIGHTFORGE_DATA_DIR` when set. Otherwise the
service uses the configured `data_dir` fallback. Treat `data/` as generated
evidence, never source.

| Path | Contents |
|------|----------|
| `data/history/` | Health snapshots, usually JSONL |
| `data/snapshots/` | Versioned state snapshots |
| `data/proposals/` | Proposal engine output |
| `data/gates/` | Validation gate state |
| `data/failures/` | Failure-mining output |
| `data/tokens/` | Token/cost rollups |
| `data/cost/` | Session cost aggregates |

### Pipeline scripts

Scripts under `scripts/harness/` include failure mining, proposal generation,
gate checks, snapshots/rollback, token tracking, and Pi/session cost parsing.
They implement pieces of the harness pipeline, not the complete self-improving
10-layer design. Inspect paths and assumptions before running them.

## Desktop reference

Verified live workstation facts:

| Component | State |
|-----------|-------|
| Compositor | Hyprland through Omarchy |
| Shell/bar | Stock Omarchy shell |
| Terminal | Ghostty |
| Login shell | `/usr/bin/bash`; zsh absent |
| Screenshot tools | Omarchy capture tools, `grim`, `slurp`, `wl-copy`, `hyprpicker` |
| Absent legacy tools | Niri, Waybar, Matugen, Rofi, satty, swappy |

Repo-owned overlays exist in `dotfiles/hypr` and `dotfiles/omarchy-user`, but
live `~/.config/hypr` and `~/.config/omarchy` are ordinary Omarchy-managed
files rather than stow symlinks. The overlays differ substantially from live
state and must not be applied blindly.

`scripts/apply-dotfiles.sh` is the canonical deployment entrypoint. It still
uses a fixed package list, but current `main` uses `--no-folding` and backups
for managed collisions. Case-by-case selection and an interactive wizard are
planned (`nightforge-5to` and `nightforge-3ah`).

## Container reference

The container system is experimental. `cmd/containerctl` implements:

```text
build <profile>
build-all
run <profile>
export <profile>
import <tar>
list
clean
```

Profiles are `toolbox`, `ad`, `re`, and `web`. Images are tagged
`localhost/offsec-<profile>:0.1.0` plus a date tag.

Runtime facts:

- `run` mounts one selected host directory at `/work`.
- The five operator roots are not automatically mounted.
- `--userns=keep-id` is not used.
- `NET_RAW` and `NET_ADMIN` are currently broad defaults.
- Bridge networking provides outbound NAT, not offline isolation.
- No `offsec-*` images were present on the audited host.

See [CONTAINER.md](CONTAINER.md) and Beads issue `nightforge-4rh`.

## Observability

`10-layer-stack/observability-stack/` contains the optional host-metrics
Prometheus/Grafana/node-exporter compose stack. It is operator-started and not
part of desktop autostart. Trace/LLM observability is external to this repo.

## Historical performance measurements

Older docs contain point-in-time boot, memory, terminal-startup, and container
build measurements. Treat those as dated evidence, not current guarantees.
Regenerate measurements before using them in decisions.
