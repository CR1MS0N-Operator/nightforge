# NightForge Technical Reference

[Back to the overview](../README.md) · [Installation](INSTALL.md) · [Architecture](../ARCHITECTURE.md)

Current technical notes for the desktop stack, container profiles, operator
terminal, and performance baseline. The TETHER dashboard (`cmd/harnessd`), its
API and pipeline scripts, the experimental Rust harness, and the in-repo
observability stack were retired per
[ADR 0008](adr/0008-retire-tether-and-harnessd.md).

## Repository command-line tools

All first-party tools are Go CLIs using the standard library only.

| Tool | Role |
|------|------|
| `cmd/auditctl` | Read-only host and repository security audit |
| `cmd/local-agent-audit` | Deterministic local-agent audit wrapper with provenance and baseline diffing |
| `cmd/audit-review` | Deterministic audit-review kit, labeling, assembly, and scoring |
| `cmd/containerctl` | Rootless Podman Capability Pack CLI |
| `cmd/theme-adapter` | Opt-in folder registry runner for apps Omarchy does not theme natively; see [Theme adapters](THEME-ADAPTERS.md) |
| `cmd/rotation-policy` | Wallpaper Reel theme-sync follow/hold mode switch; see [Rotation policy](THEME-ROTATION-POLICY.md) |
| `cmd/infinitary-theme-sync` | Maps the live Omarchy/Aether palette onto Infinitary theme seeds through the theme hook |

## Desktop Stack

Wayland desktop built on Omarchy: Hyprland for window management and the
Omarchy shell for bar/overlay/widgets. NightForge dotfiles live in
`dotfiles/hypr/.config/hypr/` and `dotfiles/omarchy-user/.config/omarchy/`;
`scripts/apply-dotfiles.sh` is the only supported deployment path.

| Component | Role |
|-----------|------|
| **Hyprland** | Wayland compositor (Omarchy default) |
| **Omarchy shell** | QML shell: overlay widgets (StackView) + per-screen bar |
| **Omarchy theming** | Material You color extraction, template-based re-theming |
| **Ghostty** | GPU terminal, SIGUSR1 config reload for theme switching |
| **Zsh + Starship** | Prompt + operator terminal framework (<100ms startup) |
| **Podman** | Rootless container profiles (toolbox, ad, re, web) |

### Design Decisions (condensed)

- **Hyprland over Niri** — Omarchy's default compositor, mature ecosystem,
  Lua config, auto-reload on save.
- **Omarchy shell over eww/AGS** — GPU-accelerated QML, watcher-based scripts
  (no polling loops), live Omarchy color sync.
- **Omarchy theming** — `nightforge` user theme in
  `dotfiles/omarchy-user/.config/omarchy/themes/` keeps the crimson identity;
  Omarchy generates themed configs for Ghostty/GTK/Qt/Neovim/btop/Mako/Rofi/Starship.
- **Rootless Podman over Docker** — no daemon, images run as a non-root
  `operator` user, explicit `/work` mount only, export/import for air-gapped work.
- **Ghostty over Kitty/Alacritty/WezTerm** — multi-config dark/light maps to
  OPSEC theme switching; SIGUSR1 reload.

Full rationale in [docs/DECISIONS.md](DECISIONS.md).

### Container Profiles

Rootless Podman profiles, layered on a shared `toolbox` base:

| Profile | Purpose | Key Tooling |
|---------|---------|-------------|
| `toolbox` | Base runtime + Python | git, tmux, neovim, python, curl, jq, yq |
| `ad` | Active Directory engagement | Impacket, krb5, Samba, LDAP utilities |
| `re` | Reverse engineering | radare2, GDB, pwntools, ROPgadget, capstone, unicorn, one_gadget |
| `web` | Web recon | nmap, rustscan, amass, naabu, httpx, dnsx, ffuf, webanalyze, gitleaks, cloud_enum |

```bash
./modules/container/scripts/container.sh build-all   # build all profiles
./modules/container/scripts/container.sh build ad    # build one
./modules/container/scripts/container.sh run ad      # mount WORK_DIR (default: cwd) at /work
./modules/container/scripts/container.sh export ad   # air-gapped export .tar
```

> **Status:** Manifests, Containerfiles, and the Go CLI are version-controlled
> and implemented. Verify current tool behavior before operational use; the
> known runtime-contract gaps are documented in [CONTAINER.md](CONTAINER.md).

### Operator Terminal Framework

Contextual shell (dotfiles/operator-terminal): VPN/WireGuard status, active
engagement context, network awareness, podman status, git context, system
health, MITRE ATT&CK technique logging (`mitre log T1059.004 "…"`).

---

## Performance & Benchmarks

Historical measurements from the operator workstation (i3-10105F, GTX 1650),
not a performance guarantee or a benchmark from this documentation change:

| Metric | Value |
|--------|-------|
| Boot (systemd-analyze) | ~21.3s total (man-db 6.9s top offender) |
| Idle RAM | ~1.8 GB (Hyprland + Omarchy shell) |
| Terminal startup | ~87ms (operator framework) |
| Container build (toolbox) | ~3m45s first, ~30s cached |

Run `./scripts/benchmark/system-baseline.sh` for a full baseline
(`docs/benchmarks/` is gitignored — generated reports).

---

## Design Principles

1. **Reproducible by default.** Configs and manifests version-controlled; a
   fresh install should produce an identical environment.
2. **Minimal attack surface.** No Docker daemon, rootless containers, explicit
   mounts only.
3. **OPSEC-aware workflows.** Theme switching, VPN-aware terminal, engagement
   isolation, MITRE technique logging.
4. **Local-first.** All tooling runs locally; export/import for air-gapped ops.
5. **Maintainable over clever.** Boring tech (bash, Lua, Go, Rust) with
   documented trade-offs.
