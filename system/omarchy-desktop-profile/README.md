# Omarchy 4.6.0 Minimal Offsec & Agentic Desktop Profile

Versioned snapshot of NightForge's `omarchy update`-durable system drop-ins and user systemd units (zero edits under `/usr/share/omarchy/`).

- **Vault ADR:** `~/Documents/ai-lab-vault/05-Architecture/adr-omarchy-desktop-profile-2026-12-20.md`
- **Decision Ledger:** `#409` in `~/Documents/ai-lab-vault/40-Memory/cr1ms0n-decisions.md`
- **Bead:** `ai-lab-vault-4s6a` (`CLOSED`)

## Contents
- `etc/sysctl.d/zz-local.conf` — `vm.swappiness=10`, `vm.vfs_cache_pressure=50` (sorts after `99-omarchy-sysctl.conf`)
- `etc/sysctl.d/99-local-hardening.conf` — offsec-safe KSPP sysctls (keeps `ptrace_scope=1`, `ip_forward=1`, `unprivileged_userns_clone=1`)
- `etc/modprobe.d/zz-local-blacklist.conf` — unused BT/Wi-Fi/TB/FireWire/FS/net protos (keeps `squashfs`, `kvm`, `nvidia*`)
- `etc/systemd/system/user@1000.service.d/memlock.conf` — `LimitMEMLOCK=infinity` (amended 2026-12-21 from `24G`)
- `etc/systemd/sleep.conf.d/99-no-hibernate.conf` — `AllowHibernation=no` (`gpu_unlock` safety guardrail)
- `etc/systemd/system/cr1ms0n-observability.{target,timer}` — starts `docker` + `langfuse-otlp-bridge` 30s after boot
- `etc/systemd/system/cr1ms0n-lab.target` — on-demand `k3s` + `postgresql` + `llama-host-bridge`
- `user-systemd/llm.slice` & `user-systemd/local-fleet.service.d/override.conf` — isolates on-demand `local-fleet` from `app.slice` `systemd-oomd` kills
- `user-systemd/app.slice.d/memory.conf` — sets `MemoryHigh=85%` on user `app.slice` without touching `session.slice` (`ai-lab-vault-s1gi.5`)
- `uwsm-env/90-shell-rhi-glyph.conf` — sets `QSG_RHI_BACKEND=vulkan` and `QSG_DISTANCEFIELD_MAX_TEXTURE_SIZE=4096` for 180Hz NVIDIA Quickshell smoothness and bounded RSS (`ai-lab-vault-s1gi.4`)
- `user-systemd/cr1ms0n-cache-clean.{service,timer}` — weekly cleanup of `~/.cache/{trivy,yay,ms-playwright}`

## Restore / Apply
```bash
sudo cp -r etc/* /etc/
sudo sysctl --system
sudo systemctl daemon-reload
sudo systemctl enable --now cr1ms0n-observability.timer

cp -r user-systemd/* ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now cr1ms0n-cache-clean.timer local-fleet.socket
```

## Verify
```bash
sysctl vm.swappiness vm.vfs_cache_pressure kernel.kptr_restrict kernel.yama.ptrace_scope
systemctl show user@1000.service -p LimitMEMLOCK
systemctl --user show local-fleet.service -p Slice -p KillMode
systemctl is-active apparmor.service fstrim.timer lactd nvidia-persistenced
```
