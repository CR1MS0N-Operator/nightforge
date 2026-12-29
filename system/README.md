# NightForge Host Profile (`system/`)

Canonical declarative OS hardening, kernel sysctl, AppArmor, auditd, cgroup v2 resource isolation, and Omarchy 4.6 performance configuration for a minimal NightForge workstation.

Nothing under `system/` is applied automatically by the repository. Privileged `/etc/` files are installed deliberately by the operator; user-scope files live under `~/.config/`. Read-only drift verification is performed by `auditctl` (`sys.host-profile`) against [profile.json](profile.json).

## Layout

| Directory | Scope | Contents |
|---|---|---|
| [profile.json](profile.json) | Declarative contract | Machine-readable expected sysctl invariants, non-breakage invariants, and user-scope drop-ins verified by `auditctl` |
| [hardening/](hardening/) | Privileged `/etc/` + user controls | AppArmor, `auditd` rules, coredump limits, DNS-over-TLS, `sshd` tailnet ordering, sudoers, `btop` capability hook, private `TMPDIR` |
| [omarchy-desktop-profile/](omarchy-desktop-profile/) | Omarchy 4.6 host + user profile | KSPP sysctls (`99-local-hardening.conf`), VM tuning (`zz-local.conf`), module blacklist, `LimitMEMLOCK=infinity`, `99-no-hibernate.conf`, `llm.slice`, `app.slice` `MemoryHigh=85%` (`s1gi.5`), `uwsm/env.d/90-shell-rhi-glyph.conf` (`s1gi.4`) |
| [optimizations/](optimizations/) | Hardware tuning | CPU, memory, network RPS, NVMe, and boot optimization scripts (opt-in reference) |

## Non-Breakage Invariants (Offensive Security + Agentic Host)

Every hardening pass MUST preserve these invariants (verified by `auditctl`):

1. `kernel.yama.ptrace_scope = 1` (never `2`) — keeps `gdb`/`strace`/RE working for parent-child debugging.
2. `net.ipv4.ip_forward = 1` — required for Docker, Podman bridge networking, k3s, Tailscale, and pivoting.
3. `kernel.unprivileged_userns_clone = 1` — required for rootless Podman (`containerctl`), `bwrap`, and Chromium/Electron sandboxes.
4. `squashfs` stays un-blacklisted — required for AppImages and containers.
5. CPU vulnerability mitigations stay enabled — never `mitigations=off` on an offsec host.
6. Zero edits under `/usr/share/omarchy/` — all overrides survive `omarchy update`.
7. Never run `pacman -Rcns` — always `pacman -Rns` with reverse-dependency checks.
