# Container Profile Decisions (locked)

> **Status note (2026-12-06):** this is historical design input. It explains the
> original directory-contract intent, but the current `cmd/containerctl` runtime
> does not automatically mount the five operator roots. Treat `docs/CONTAINER.md`
> as the current operational reference.


Goal: Exegol-style portability without a kitchen-sink image.

Principles:
- Explicit bind mounts only (no implicit home mounts)
- Per-engagement tooling (Mythic/Dradis are NOT host services)
- Host stays minimal; container provides “operator workspace”
- Reuse workstation directory contract:
  ~/engage, ~/loot, ~/notes, ~/exploitdev, ~/projects

Runtime:
- Default: podman rootless
- Compat: docker+compose only when required by a toolchain

Non-goals:
- Replacing Arch/archiso roadmap (containers complement, don’t replace)
- Cloud/AI features (deferred to AI-VM profile)

