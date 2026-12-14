# NightForge Architecture

[Documentation index](docs/README.md) · [Architecture guide](docs/guides/architecture-guide.md) · [Decision records](docs/adr/README.md) · [Roadmap](ROADMAP.md)

NightForge is a single-operator Arch Linux workstation repository. Its current
operator-facing subsystems are workstation installation/configuration,
Omarchy/Hyprland desktop configuration, rootless container toolchains, the
reproducible security audit, and the optional host-metrics stack.

NightForge is also the workstation substrate for the wider operator projects:
[C4](https://github.com/CR1MS0N-Operator/c4) for C2 lifecycle control,
[Lantern/ACLGuard](https://github.com/CR1MS0N-Operator/Lant3rn) for Active
Directory permission auditing, [V3IL](https://github.com/CR1MS0N-Operator/V3IL)
for adversarial-validation infrastructure, and [Azrael Security](https://azraelsecurity.vercel.app)
for the public research record. Those are separate projects with planned or
file-based handoff contracts, not code bundled into this repository.

The repository still contains the Go `harnessd`/TETHER dashboard and the early
Rust GN harness. They are documented because their code is present, but they
are supporting legacy/experimental components rather than NightForge headline
projects.

The Go module is `github.com/CR1MS0N-Operator/nightforge` (`go 1.26.5`), with
`go-chi/chi/v5` as its only external Go dependency.

---

## 1. Workstation installation and configuration

`install.sh` is intentionally narrow: it installs pacman packages selected by
`profiles/*.profile`, optionally adds the container host packages, creates the
standard operator directories, and links `NIGHTFORGE_ROOT` (default
`~/.local/share/nightforge`) to the checkout. It does **not** deploy dotfiles.

```text
profiles/*.profile
    │ references
    ▼
manifests/*.pacman.txt ──▶ install.sh ──▶ pacman packages
                              │
                              ├─▶ ~/engage ~/loot ~/notes ~/exploitdev ~/projects
                              └─▶ NIGHTFORGE_ROOT symlink

dotfiles/* ──▶ scripts/apply-dotfiles.sh (GNU stow) ──▶ $HOME
```

Deployment profiles:

| Profile | Manifest input | Terminal addition |
|---------|----------------|-------------------|
| `local-only` | `manifests/base.pacman.txt` | — |
| `solo-operator` | base + `manifests/solo.pacman.txt` | Ghostty |
| `team-operator` | base + `manifests/team.pacman.txt` | Kitty |

`--with-container` appends `manifests/container.pacman.txt` for the rootless
Podman host dependencies. `--dry-run` prints the package and directory plan
without changing the host.

### Engagement layout

`create-engagement.sh`, `init-engagement.sh`, and `tmux-engage.sh` implement
the directory contract documented in `scripts/engagement/README.md`:

```text
~/engage/<name>/       working files, recon output, reports
~/loot/<name>/         sensitive artifacts (0700)
~/notes/<name>/        notes
~/exploitdev/<name>/   exploit development
```

`init-engagement.sh` points `~/engage/current` at the selected engagement,
archiving a legacy real-directory `current` under `~/engage/.archive/` before
replacing it with a symlink. `tmux-engage.sh` creates or attaches an
`eng-<name>` session with `recon`, `loot`, `notes`, `exploitdev`, and `server`
windows. `current`, `base`, and `ops` are reserved names.

---

## 2. Desktop configuration

The desktop is Omarchy on Hyprland. NightForge does **not** ship a custom
Niri/Quickshell/Matugen shell. Omarchy owns the compositor defaults, shell,
bar, menus, screenshot tools, and most application theme generation; this
repository layers operator-specific configuration on top.

```mermaid
graph TB
    subgraph Repo["NightForge repository"]
        HYPR["dotfiles/hypr/.config/hypr<br/>hyprland.lua + overrides"]
        OMUSER["dotfiles/omarchy-user/.config/omarchy<br/>nightforge theme + menu entries"]
        TERM["dotfiles/operator-terminal<br/>operator-init.sh + modules"]
        HELPERS["dotfiles/scripts/.local/bin<br/>operator helpers"]
        SYSTEMD["dotfiles/systemd/.config/systemd/user<br/>mpd + wallpaper timer"]
    end

    STOW["scripts/apply-dotfiles.sh<br/>GNU stow"]
    HOMEHYPR["~/.config/hypr"]
    HOMEOM["~/.config/omarchy"]
    HOMEbin["~/.local/bin"]
    HOMESYSTEMD["~/.config/systemd/user"]

    subgraph Runtime["Live Omarchy session"]
        BOOT["Omarchy bootstrap + defaults"]
        NF["NightForge overrides<br/>monitors/input/bindings/looknfeel/windowrules/autostart"]
        SHELL["Omarchy shell, bar, menus,<br/>screenshot/capture tools"]
        THEME["Omarchy theme generation"]
    end

    HYPR --> STOW
    OMUSER --> STOW
    TERM --> STOW
    HELPERS --> STOW
    SYSTEMD --> STOW
    STOW --> HOMEHYPR
    STOW --> HOMEOM
    STOW --> HOMEbin
    STOW --> HOMESYSTEMD
    HOMEHYPR --> BOOT
    BOOT --> NF
    HOMEOM --> THEME
    HOMEOM --> SHELL
    NF --> SHELL
```

Important files:

- `dotfiles/hypr/.config/hypr/hyprland.lua` loads Omarchy's bootstrap and
  defaults, then NightForge's `monitors`, `input`, `bindings`, `looknfeel`,
  `windowrules`, and `autostart` modules.
- `dotfiles/hypr/.config/hypr/bindings.lua` adds a small operator-specific
  layer for browser launch, container inspection, and wallpaper rotation. Per
  the documentation OPSEC policy, the exact bindings are not duplicated here.
- `dotfiles/hypr/.config/hypr/windowrules.lua` adds generic settings-dialog
  floating plus workspace assignments for browser, Obsidian, and Steam.
- `dotfiles/omarchy-user/.config/omarchy/themes/nightforge/colors.toml` keeps
  the crimson NightForge identity inside Omarchy's theme system.
- `dotfiles/omarchy-user/.config/omarchy/extensions/omarchy-menu.jsonc` adds
  guarded operator-tool menu entries (`lazygit`, `lazydocker`, `btop`, `yazi`,
  `lazysql`, `k9s`); entries remain hidden when the tool is not installed.
- `dotfiles/systemd/` carries the user `wallpaper-rotate` timer/service and
  `mpd.service`.

`dotfiles/operator-terminal/` is a shell-startup framework, not a desktop
shell: `operator-init.sh` prints a compact banner/fastfetch header and runs
every executable module in `modules/`. There are currently 15 modules covering
VPN/network/git/engagement context, containers, tmux, disk, MITRE logging,
workspace mode, Obsidian, and custom tips.

---

## 3. Rootless container toolchains

Container profiles live under `modules/container/` and are managed by the Go
CLI in `cmd/containerctl`. `modules/container/scripts/container.sh` is a thin
compatibility wrapper: it builds and execs `bin/.containerctl-dev` when Go is
available, or falls back to `NIGHTFORGE_CONTAINERCTL`, `bin/containerctl`, or
a `containerctl` binary in `PATH` for offline/air-gapped use.

```text
modules/container/toolbox/Containerfile
    │ base image: localhost/offsec-toolbox:0.1.0
    ├─▶ modules/container/web/Containerfile  → localhost/offsec-web:0.1.0
    ├─▶ modules/container/re/Containerfile   → localhost/offsec-re:0.1.0
    └─▶ modules/container/ad/Containerfile   → localhost/offsec-ad:0.1.0
```

Commands:

```bash
./modules/container/scripts/container.sh build-all
./modules/container/scripts/container.sh build web
./modules/container/scripts/container.sh run web
./modules/container/scripts/container.sh export ad
./modules/container/scripts/container.sh import offsec-ad-0.1.0-<date>.tar
```

Builds use Podman's isolated bridge networking for package installation, not
host networking. Each build tags both the semantic version (`0.1.0`) and the
build date (`YYYYMMDD`). Export writes a Docker-archive tar into `EXPORT_DIR`
(default: caller's current directory).

Runtime is rootless Podman with `--userns=keep-id` and `no-new-privileges`.
The CLI drops all capabilities and adds back only `NET_RAW` (never
`NET_ADMIN`), runs the image's non-root `operator` user, uses bridge
networking, and mounts one caller-selected directory:

```text
WORK_DIR (default: caller's cwd) → /work:Z
```

Initial image builds are network-dependent: the Containerfiles pull the Arch
base image, pacman packages, Python packages, Go-built tools, and GitHub
sources. The Arch base is digest-pinned, Python requirements are installed
with `--require-hashes`, Go tool modules and Ruby gems are exactly pinned
(gems are SHA-256 verified before install), and cloud_enum is pinned to an
immutable commit. Pacman packages remain rolling signed Arch packages, so
image rebuilds are the update mechanism. Export/import is the supported path
for moving the resulting images to an offline target.

---

## 4. Supporting component: harnessd/TETHER dashboard

`cmd/harnessd` is a small Go HTTP service. It loads `internal/config`, sets
the collector data directory, builds `internal/api.NewRouter()`, and listens
on `127.0.0.1:9191` by default. The dashboard assets are embedded from
`web/` through the root `embed.go`; there is no separate frontend build,
database, or npm runtime.

TETHER is documented here as a supporting legacy component because the code
and scripts remain in the repository. It should not be presented as a current
headline NightForge project or as proof that the broader two-stack design is
implemented.

### Served routes

The authoritative route list is `internal/api/routes.go`:

| Route | Source |
|-------|--------|
| `GET /api/v1/health` | parsed from `$HOME/local-dashboard/logs/system-health.log` |
| `GET /api/v1/services` | known service port checks |
| `GET /api/v1/ports` | listening TCP ports from `lsof` |
| `GET /api/v1/tasks` | automation task state |
| `GET /api/v1/analysis` | cross-referenced health/service/task summary |
| `GET /api/v1/logs` | log file list or tail (`file`, `lines` query parameters) |
| `GET /api/v1/usage` | token/cost records from `data/tokens/current.json` |
| `GET /api/v1/layers` | layer implementation state from pipeline outputs |
| `GET /api/v1/layers/l4/failures` | `data/failures/failures.json` |
| `GET /api/v1/layers/l5/proposals` | `data/proposals/proposals.json` |
| `GET /api/v1/layers/l6/gates` | `data/gates/gates.json` |
| `GET /api/v1/layers/l7/snapshots` | `data/snapshots/` and `snapshot-log.json` |
| `GET /api/v1/alerts` | threshold alerts derived from health/services |
| `GET /api/v1/history` | existing health JSONL history, up to 30 days by query |
| `GET /api/v1/discovery` | herdr and Langfuse endpoint discovery |
| `GET /api/v1/config` | effective service metadata from the loaded config |
| `GET /api/v1/notifications` | pending notifications |
| `POST /api/v1/notifications/read` | mark notifications read |
| `DELETE /api/v1/notifications` | clear notifications |
| `GET /api/v1/events` | server-sent event stream |
| `GET /*` | embedded static files from `web/` |

The served API does **not** include `/api/v1/routes`, `/api/v1/cost`,
`/api/v1/sessions`, `/api/v1/snapshots`, or `/metrics`. Add any of those only
on the served `internal/api` router when a real consumer needs them.

TETHER is unauthenticated because it is loopback-only. Its boundary is
defense in depth rather than a remote-access credential: exact loopback bind
validation, loopback `Host` validation, cross-site fetch-metadata rejection,
loopback-only CORS, a custom header on state-changing requests, CSP and other
browser hardening headers, bounded request headers/timeouts, and bounded file
and subprocess reads in collectors.

### Data resolution and pipeline inputs

Pipeline data resolves in this order:

1. `NIGHTFORGE_DATA_DIR`
2. `data_dir` in `~/.config/tether/config.json`
3. `$HOME/nightforge/data`

`scripts/harness/` writes the same layout:

| Path | Producer | Consumer |
|------|----------|----------|
| `failures/failures.json` | `failure-miner.sh` | L4 endpoint/layer state |
| `proposals/proposals.json` | `proposal-engine.sh` | L5 endpoint/layer state |
| `gates/gates.json` | `gate-check.sh` | L6 endpoint/layer state |
| `snapshots/` | `snapshot-config.sh` | L7 endpoint/layer state |
| `tokens/current.json` | `token-tracker.sh` + `cmd/token-rollup` | usage endpoint/L8 state |
| `cost/pi-costs.json` | `pi-session-parser.sh` | L8 state |
| `history/health-YYYY-MM-DD.jsonl` | pre-existing/operator-generated history | history endpoint |

The served daemon currently parses current health on each request. It does
not start the older five-minute collector ticker (`collector.Init` is not
called by `cmd/harnessd`), so new health JSONL rows are not written by
`harnessd` itself.

---

## 5. Reproducible security audit and host hardening

`cmd/auditctl` and `internal/audit` implement a read-only, non-root security
audit for both the host and repositories. `cmd/local-agent-audit` wraps a
standard local-agent run with deterministic output locations, baseline diffing,
and provenance.

```text
auditctl
  ├─ system checks: credential files, token sweep, agent/MCP config,
  │   ssh/sshd, firewall, shell history, keyring, loopback services,
  │   container defaults, CPU mitigations, firmware, kernel/sysctl,
  │   security tooling, package updates
  └─ repo checks: tracked/history secrets, gitignore, file modes,
      remotes, GitHub Actions, containers, dependency CVEs, policy files
        │
        ▼
audit-<UTC>.json/.md + latest.json/.md (+ optional baseline/diff/provenance)
        │
        └─ Needs root commands listed, never executed
```

Important properties:

- Secret evidence contains rule names, file locations, and line numbers —
  never matched secret values.
- `--baseline` compares stable finding identities; a finding is resolved only
  when its check actually ran again.
- sshd parsing follows first-value-wins semantics, expands quoted/relative
  `Include` arguments, stops at comments, and ignores `Match` blocks for the
  global configuration.
- npm audit output is parsed as JSON from stdout; individual advisories carry
  their own severity and identity so baseline diffs can track them.
- `local-agent-audit` refuses root, writes under `~/security-audit/runs` by
  default, records provenance inline with the run, and files reviewer reports
  only against evidence published by that run.

Host-hardening configuration and the owner runbook live in
`system/hardening/` and `docs/security/HOST-HARDENING.md`: sshd tailnet
ordering/config, Tailscale policy, auditd rules, AppArmor workflow, sudo
timestamp, PATH ordering, btop capability removal, core-dump/TMPDIR controls,
and blocky DNS-over-TLS forwarding. These files are documentation/config
input; nothing is applied automatically by the repository.

---

## 6. Optional host-metrics stack

`10-layer-stack/observability-stack/` is an operator-started Docker Compose
stack for host metrics only:

| Service | Exposure | Role |
|---------|----------|------|
| Prometheus | 127.0.0.2:31745 | scrapes node-exporter |
| Grafana | 127.0.0.1:31746 | dashboard |
| node-exporter | private compose network only, container port 31750 | host CPU/memory/disk/load metrics |

The Grafana admin password is required through `.env`; compose fails at parse
time if it is absent. Trace/LLM observability is external to this repository:
the canonical Langfuse endpoint is `127.0.0.1:50598`. The duplicate Langfuse
and OTel Collector formerly in this repo were retired on 2026-10-19.

---

## 7. GN harness experiment

`harness/` is an early Rust TUI/agent process manager (`gn`) using `ratatui`,
`crossterm`, `tokio`, and ACP over stdio. It is separate from the Go
`harnessd` dashboard. The current runtime loads `~/.config/harness/config.toml` (see
`harness/config.example.toml`), renders panes, starts configured agent
commands, and can talk to herdr over its Unix socket. Many capabilities in
`harness/handbook.md` — tool registries, hooks, compaction, observability,
approval gates — are implementation priorities, not present behavior.

---

## Dependencies

| Area | Required/used |
|------|---------------|
| Installer | Arch `pacman`, `sudo`, GNU stow for dotfile deployment |
| Desktop | Omarchy, Hyprland, Ghostty/Kitty, zsh, starship, tmux |
| Containers | Podman, conmon, crun, slirp4netns, netavark, aardvark-dns, fuse-overlayfs |
| harnessd dashboard | Go 1.26.5-compatible toolchain, `lsof`, standard Linux proc/sys utilities |
| Audit | Go; optional `govulncheck`, `cargo-audit`, npm for dependency scans |
| Observability | Docker + Docker Compose |
| GN harness | Rust toolchain for `harness/` |

---

## Known gaps

1. The Omarchy/Hyprland dotfiles are statically checked in CI but still need
   a smoke test on a live Omarchy session.
2. The served harnessd router has no `/metrics` endpoint. Adding one is a code
   change, not a documentation fix.
3. Container runtime docs previously promised full directory-contract mounts;
   the current CLI still mounts only `WORK_DIR`. Treat that broader contract as
   a feature gap until code changes land.

## Design decisions

See [docs/adr/README.md](docs/adr/README.md) for structured current decision
records and [docs/DECISIONS.md](docs/DECISIONS.md) for the older narrative
rationale. The [architecture guide](docs/guides/architecture-guide.md) adds
system-context, repository-map, and engagement-dataflow diagrams. When prose
conflicts with the code, the code is the runtime truth and the decision record
should be amended deliberately.
