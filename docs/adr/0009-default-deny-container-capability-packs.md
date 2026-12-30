---
status: accepted
---

# 0009: Default-deny hardening and UID preservation for container capability packs

`containerctl` previously launched every offensive container profile with blanket `--cap-add=NET_RAW --cap-add=NET_ADMIN`, no `--cap-drop=ALL`, no `no-new-privileges`, and no `--userns=keep-id` (relying on an insecure `chmod 777 .` prompt for host file writes). Updating ADR 0002, every Capability Pack now launches with `--cap-drop=ALL`, `--security-opt=no-new-privileges:true`, `--userns=keep-id`, a PID limit, and a narrow single `WORK_DIR:/work:z` mount, granting only explicitly declared per-profile capabilities (with elevated flags like `--net-admin` or `--ptrace` opt-in).

## Consequences

- Eliminates the `chmod 777 .` workaround while keeping host-written engagement artifacts owned by the invoking operator UID.
- Profiles such as `toolbox`, `web`, and `re` run with zero Linux capabilities by default; network-level capabilities are scoped only to profiles or explicit invocations that require them.
