# NightForge Threat Model

Last updated: 2026-12-30

This document is the repository-local security model for NightForge. The
operator-confirmed posture is that NightForge is intended for external users
to adopt in their own environments and that there are **no accepted security
risks**. Each installation is operator-facing rather than multi-tenant, but
the implementation must still protect users on shared or multi-user hosts.

## 1. Scope

In scope:

- workstation installer, profiles, scripts, dotfiles and workflow-directory
  automation in this repository;
- `containerctl`, container profiles, and rootless Podman invocation;
- `auditctl`, `local-agent-audit`, and `audit-review` read-only auditing and
  deterministic review;
- theme tooling (`theme-adapter`, `rotation-policy`, `infinitary-theme-sync`)
  and host-hardening inputs;
- GitHub Actions and the deterministic security-scan configuration.

Retired components are outside the current threat surface: the TETHER
dashboard (`cmd/harnessd`), its pipeline scripts, the experimental Rust
`harness/` crate, and the `10-layer-stack/` observability stack were removed
per [ADR 0008](../adr/0008-retire-tether-and-harnessd.md).

Out of scope:

- compromise of the operator's own operating-system account, root compromise,
  physical access, or malicious kernel/hypervisor activity;
- upstream vulnerabilities in Arch Linux, Podman, Go, Rust, container base
  images, or package repositories except insofar as this repository chooses
  and invokes those dependencies;
- external services merely referenced by documentation, such as the canonical
  Langfuse deployment, unless their configuration is present here;
- operator-private state that must never be committed, including `data/`,
  deployed dotfile state, engagement data, and local secret stores.

Calling a boundary out of scope is not an accepted risk. It means the
repository cannot enforce that boundary; controls that this repository does
implement must fail closed.

## 2. Assets

| Asset | Impact if compromised |
|-------|-----------------------|
| Operator workstation and user-account integrity | Local command execution, theft of engagement material, persistence, or tampering with audit evidence |
| Credentials and tokens in the operator home directory | Compromise of connected infrastructure, Git hosting, secret stores, observability, or target environments |
| Engagement workspaces, loot, notes, exploit-development files, and project checkouts | Disclosure or corruption of sensitive security work |
| Audit output and telemetry under `data/` | Disclosure of host configuration, service inventory, or operational metadata; false assurance if tampered with |
| Container workspace writes and image integrity | Host-file corruption through mounted paths or execution of malicious tooling |
| GitHub repository history and CI integrity | Permanent public OPSEC exposure, malicious workflow execution, or compromised downstream users |

## 3. Trust boundaries and entry points

| Entry point | Reachability | Authentication / boundary control |
|-------------|--------------|-----------------------------------|
| Workstation shell scripts and theme hooks | Local operator shell | Run with the invoking user's authority; inputs are operator-controlled, while log and target-derived content must be treated as untrusted text |
| `containerctl` and container shell wrappers | Local operator shell | Rootless Podman; explicit argument arrays; non-root container user; explicit mounts only |
| `auditctl` / `local-agent-audit` / `audit-review` | Local operator shell | Operating-system user boundary; read-only execution; reports evidence without printing secret values |
| Theme adapter and rotation tooling | Local operator shell and theme hook | Runs with the invoking user's authority; edits only operator-declared destinations and environment settings |
| GitHub Actions | GitHub push and pull-request events | `contents: read` token; pinned actions/reusable workflows; deterministic scan builds from a pinned commit |

## 4. Attacker profiles

1. **Malicious web page / browser attacker** — attempts CSRF, CORS abuse,
   DNS rebinding, or script injection against loopback services the operator
   runs outside this repository or against browser-rendered output.
2. **Other local user or less-privileged local process** — attempts to use
   loopback services, shared filesystem paths, predictable sockets, or
   world-writable directories to read or modify operator state.
3. **Internet-facing repository attacker** — scans public git history and
   documentation for credentials, network details, operational metadata, or
   supply-chain weaknesses.
4. **Supply-chain attacker** — compromises or abuses unpinned CI actions,
   upstream container packages, language packages, or tool downloads.
5. **Malicious target or untrusted data source** — returns crafted command
   output, logs, service names, filenames, or engagement artifacts that are
   later rendered in a terminal, audit report, or shell script.
6. **Network-adjacent attacker** — primarily out of scope for loopback-only
   services, but relevant if an operator exposes a container service or
   forwards a port.

## 5. Existing controls

### Filesystem, containers, and local IPC

- Container images create a stable non-root `operator` uid/gid 1000.
- `containerctl` invokes `podman` through explicit Go argument slices and
  launches with `--userns=keep-id`, `--cap-drop=ALL`,
  `--security-opt=no-new-privileges:true`, a PID limit, and one explicit
  `WORK_DIR:/work:z` mount. Profiles declare only the capabilities they need;
  today only the `ad` profile adds `NET_RAW`, with `--ptrace` opting into
  `SYS_PTRACE`.
- `toolbox.sh` and `toolbox-engage.sh` use shell arrays and explicitly named
  workflow mounts; `toolbox.sh` rejects host networking, and
  `toolbox-engage.sh` creates engagement mount directories owner-only.
- Audit checks include credential-bearing file permissions, loopback service
  authentication/CORS behavior, container defaults, shell history, keyrings,
  and repository hygiene without printing secret values.
- Theme tooling writes only the destinations and environment settings the
  operator declares in its registry or configuration.

### Repository and CI

- `.security/secscan.json` enables the estate's deterministic scanner with
  `fail_on: medium`; there is no accepted-risk baseline.
- The security-scan caller workflow pins both the reusable workflow and the
  scanner source to the same immutable commit.
- GitHub Actions are pinned to full commit SHAs and workflows declare
  `contents: read` unless a job explicitly needs more.
- Public-repository OPSEC rules in `SECURITY.md` prohibit credentials,
  internal infrastructure details, unredacted engagement data, and operator
  telemetry in git.

## 6. Security invariants

- **Secrets and OPSEC (CWE-798, CWE-200):** no real credentials, private
  keys, tokens, `.env` files, internal addresses, or unredacted engagement
  data may be committed. Runtime secrets must be owner-only, never logged,
  and never hardcoded.
- **Predictable shared paths (CWE-377, CWE-276):** security-relevant local
  IPC and token paths must be per-user and owner-only. Fixed shared paths in
  `/tmp` and world-writable workspace advice are defects.
- **Command execution (CWE-78):** subprocesses must use explicit argument
  arrays/slices. Untrusted output must never be concatenated into `sh -c`,
  `eval`, or a shell expansion path.
- **Container isolation (CWE-284):** containers must stay rootless and
  non-root, drop all capabilities by default, enable no-new-privileges,
  receive explicit mounts only, and never require world-writable host
  directories for normal operation.
- **Supply-chain integrity (CWE-829):** CI actions and reusable workflows
  must be commit-pinned with least-privilege tokens. Container/tool downloads
  must be documented as network-dependent rather than silently trusted.
- **Fail-closed auditing (CWE-636):** audit and security tooling must report
  errors or incomplete evidence as failures rather than clean results.

## 7. Open hardening gaps

These are not accepted risks:

1. `containerctl` still mounts only one `WORK_DIR`; the full five-directory
   workflow contract is implemented by `toolbox.sh`, not the main CLI. This
   is a functionality/security-usability gap because operators may mount a
   broader directory than intended to make workflows convenient.
2. The container build paths rely on upstream package and image availability.
   Pinning and verification should be strengthened as the supply-chain design
   matures.

## 8. Operational guidance

- Do not weaken file permissions, add broad CORS, or mount `$HOME` or `/`
  into containers for convenience.
- Treat scan suppressions as exceptions requiring precise reasons. A finding
  without a suppression or fix must remain visible; do not create an
  accepted-risk baseline without an explicit operator decision changing this
  document and `SECURITY.md`.
