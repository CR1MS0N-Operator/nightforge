# Container module (Podman rootless)

Canonical guide: [`docs/CONTAINER.md`](../../docs/CONTAINER.md)

This module provides the `toolbox`, `web`, `re`, and `ad` rootless Podman
profiles. Use `scripts/container.sh` (a thin wrapper around
`cmd/containerctl`) to build, run, export, import, list, and clean images.

Runtime mounts are explicit: `WORK_DIR` (default: the caller's current
directory) is mounted at `/work:z`. The wider workstation directory contract
is not mounted automatically.

Principles:
- Rootless Podman, no daemon
- Explicit mounts only (no surprise host access)
- Minimal profile scope (no “kitchen sink”)
- Export/import for offline or air-gapped transfer after the initial build

Non-goals:
- Replacing the host workstation
- Always-on host services (Mythic/Dradis are per-engagement)
