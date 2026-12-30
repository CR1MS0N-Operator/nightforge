# NightForge

NightForge is a minimal, performance-focused, hardened, modular offensive-security workstation overlay built on Omarchy/Arch Linux. It provides a declarative host profile, rootless isolated capability packs, and read-only host and local-agent security auditing, without bundling agent harnesses or bloated tool collections onto the bare-metal host.

## Language

### Workstation & Host

**Host Profile**:
The declarative set of OS hardening, kernel sysctl, AppArmor, auditd, cgroup resource limits, and Omarchy desktop performance settings that define NightForge's bare-metal baseline.
_Avoid_: Tweaks, optimization dump, system snapshot

**Workstation Dotfiles**:
Public-safe OS, compositor, shell, editor, and terminal configuration owned by NightForge and deployed via GNU Stow.
_Avoid_: Agent dotfiles, operator secrets, live host state

**Agent-Harness Dotfiles**:
Harness-specific configuration, skills, and model routing definitions for coding/offsec agents, owned exclusively outside NightForge in `cr1ms0n-dotfiles`.
_Avoid_: Mixing into NightForge dotfiles

**Canonical Package Manifest**:
The single modular declaration of packages installed on the host per operator profile, separating minimal base OS requirements from optional modules.
_Avoid_: Scattered package dumps, host export lists

### Toolchains & Isolation

**Capability Pack**:
A focused, opt-in, rootless Podman container image for one offensive-security domain (`toolbox`, `web`, `re`, `ad`) built with default-deny privileges and narrow workspace mounts.
_Avoid_: Kitchen-sink image, VM, calling every profile "toolbox"

**Engagement Workspace**:
The single caller-selected directory mounted into a Capability Pack for an authorized engagement, keeping host files and other engagements isolated by default.
_Avoid_: Full home mount, shared loot dump

### Evidence & Platform Boundaries

**Host Audit**:
A reproducible, read-only inspection of the workstation and repository posture (`auditctl`) compared against the declared Host Profile.
_Avoid_: Auto-remediation, mutating hardening script

**Agent Provenance Audit**:
A deterministic diff of local agent configurations, skills, and instruction surfaces (`local-agent-audit`) so configuration drift is provable rather than assumed.
_Avoid_: Agent telemetry, trace log

**Offsec Harness**:
The separate, ROE-enforced offensive-security agent execution runtime (`cr1ms0n-t3th3r`) that runs on top of NightForge as a sibling project by contract.
_Avoid_: TETHER, harnessd, gn, NightForge harness
