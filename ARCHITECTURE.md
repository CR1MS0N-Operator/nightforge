# NightForge Architecture

[Documentation index](docs/README.md) · [Architecture guide](docs/guides/architecture-guide.md) · [Decision records](docs/adr/README.md) · [Roadmap](ROADMAP.md)

NightForge is a single-operator Arch Linux / Omarchy workstation overlay. Its
subsystems are the declarative Host Profile (`system/`), Omarchy/Hyprland
workstation dotfiles (`dotfiles/`), default-deny rootless Podman Capability
Packs (`modules/container/` + `cmd/containerctl`), and the reproducible
read-only security audit suite (`cmd/auditctl`, `cmd/local-agent-audit`,
`cmd/audit-review`).

NightForge is also the workstation substrate for neighboring operator projects:
[C4](https://github.com/CR1MS0N-Operator/c4) for C2 lifecycle control,
`cr1ms0n-t3th3r` for ROE-enforced offsec agent execution,
[Lantern/ACLGuard](https://github.com/CR1MS0N-Operator/Lant3rn) for Active
Directory permission auditing, V3IL (private) for adversarial-validation
infrastructure, and [Azrael Security](https://azraelsecurity.vercel.app)
for the public research record. Those are separate projects integrating by
contract, not code bundled into this repository.

Legacy TETHER (`cmd/harnessd`, `scripts/harness/`, `cmd/token-rollup/`), the
experimental Rust `harness/` (`gn`) crate, and historical 10-layer vault notes
were retired from NightForge per [ADR 0008](docs/adr/0008-retire-tether-and-harnessd.md).

The Go module is `github.com/CR1MS0N-Operator/nightforge` (`go 1.26.5`) and uses
the **Go standard library only** (zero external dependencies).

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
        NF["NightForge overrides<br/>monitors/input/bindings/looknfeel/windows/autostart"]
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
  `windows`, and `autostart` modules.
- `dotfiles/hypr/.config/hypr/bindings.lua` adds a small operator-specific
  layer for browser launch, container inspection, and wallpaper rotation. Per
  the documentation OPSEC policy, the exact bindings are not duplicated here.
- `dotfiles/hypr/.config/hypr/windows.lua` adds dialog floating, per-app
  opacity fades (including Infinitary at 0.92), and opaque pins for security
  windows; workspace assignment is machine-local and not in this file.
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

Builds use host networking for package installation. Each build tags both the
semantic version (`0.1.0`) and the build date (`YYYYMMDD`). Export writes a
Docker-archive tar into `EXPORT_DIR` (default: caller's current directory).

Runtime is rootless Podman, but the current CLI does **not** pass
`--userns=keep-id` and does **not** mount the full five-directory contract. It
runs the image's non-root `operator` user, uses bridge networking, adds only
`NET_RAW` and `NET_ADMIN`, and mounts one caller-selected directory:

```text
WORK_DIR (default: caller's cwd) → /work:z
```

Initial image builds are network-dependent: the Containerfiles pull the Arch
base image, pacman packages, Python packages, Go-built tools, and GitHub
sources. Export/import is the supported path for moving the resulting images
to an offline target.

---

## 4. Reproducible security audit and host hardening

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

## Dependencies

| Area | Required/used |
|------|---------------|
| Installer | Arch `pacman`, `sudo`, GNU stow for dotfile deployment |
| Desktop | Omarchy, Hyprland, Ghostty/Kitty, zsh, starship, tmux |
| Containers | Podman, conmon, crun, slirp4netns, netavark, aardvark-dns, fuse-overlayfs |
| Audit & CLIs | Go 1.26.5+ (stdlib only); optional `govulncheck`, `cargo-audit`, npm for dependency scans |

---

## Known gaps

1. Workstation dotfiles and canonical package manifest consolidation are gated on a dedicated operator inventory review (`ai-lab-vault-s1gi.6`).
2. `archiso` ISO image generation is deliberately deferred until post-v1.0 overlay validation is complete.

## Design decisions

See [docs/adr/README.md](docs/adr/README.md) for structured current decision
records and [docs/DECISIONS.md](docs/DECISIONS.md) for the older narrative
rationale. The [architecture guide](docs/guides/architecture-guide.md) adds
system-context, repository-map, and engagement-dataflow diagrams. When prose
conflicts with the code, the code is the runtime truth and the decision record
should be amended deliberately.
