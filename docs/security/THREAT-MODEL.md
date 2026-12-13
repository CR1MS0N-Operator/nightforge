# NightForge Threat Model

Last updated: 2026-12-13

This document is the repository-local security model for NightForge. The
operator-confirmed posture is that NightForge is intended for external users
to adopt in their own environments and that there are **no accepted security
risks**. Each installation is operator-facing rather than multi-tenant, but
the implementation must still protect users on shared or multi-user hosts.

## 1. Scope

In scope:

- workstation installer, profiles, scripts, dotfiles and workflow-directory
  automation in this repository;
- `harnessd`, its embedded dashboard, HTTP API, SSE stream, collector code,
  and harness pipeline scripts;
- `containerctl`, container profiles, and rootless Podman invocation;
- `auditctl` and `local-agent-audit` read-only auditing;
- the experimental Rust GN harness and its Unix-socket client;
- the optional observability compose stack;
- GitHub Actions and the deterministic security-scan configuration.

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
| `~/.config/tether/dashboard-token` | Full access to the local `harnessd` API and dashboard as that local user |
| Engagement workspaces, loot, notes, exploit-development files, and project checkouts | Disclosure or corruption of sensitive security work |
| Audit output and telemetry under `data/` | Disclosure of host configuration, service inventory, or operational metadata; false assurance if tampered with |
| Container workspace writes and image integrity | Host-file corruption through mounted paths or execution of malicious tooling |
| GitHub repository history and CI integrity | Permanent public OPSEC exposure, malicious workflow execution, or compromised downstream users |

## 3. Trust boundaries and entry points

| Entry point | Reachability | Authentication / boundary control |
|-------------|--------------|-----------------------------------|
| `harnessd` HTTP API, SSE stream, and embedded UI | Loopback only; startup rejects non-loopback `listen_addr` | SHA-256 HTTP Digest auth on every route; owner-only generated token; loopback-only `Host`; exact same-loopback `Origin` when present; custom-header CSRF check for mutations; no CORS |
| Static dashboard runtime | Same loopback origin as `harnessd` | Uses only embedded local assets and a restrictive CSP; no runtime CDN dependency |
| Harness and workstation shell scripts | Local operator shell | Run with the invoking user's authority; inputs are operator-controlled, while log and target-derived content must be treated as untrusted text |
| `containerctl` and container shell wrappers | Local operator shell | Rootless Podman; explicit argument arrays; non-root container user; explicit mounts only |
| `auditctl` / `local-agent-audit` | Local operator shell | Operating-system user boundary; read-only execution; reports evidence without printing secret values |
| GN harness `herdr` Unix socket | Local same-user IPC | Per-user data-directory socket (`$XDG_DATA_HOME/herdr/herdr.sock` or `~/.local/share/herdr/herdr.sock`), not a fixed shared `/tmp` path; `HERDR_SOCKET_PATH` is an explicit override |
| Observability stack | Operator-started loopback services | Grafana requires an operator-provided password. Prometheus and node-exporter are loopback-only but currently unauthenticated; treat this as an open hardening gap, not an accepted risk |
| GitHub Actions | GitHub push and pull-request events | `contents: read` token; pinned actions/reusable workflows; deterministic scan builds from a pinned commit |

## 4. Attacker profiles

1. **Malicious web page / browser attacker** — attempts CSRF, CORS abuse,
   DNS rebinding, or script injection against a locally running dashboard.
2. **Other local user or less-privileged local process** — attempts to use
   loopback services, shared filesystem paths, predictable sockets, or
   world-writable directories to read or modify operator state.
3. **Internet-facing repository attacker** — scans public git history and
   documentation for credentials, network details, operational metadata, or
   supply-chain weaknesses.
4. **Supply-chain attacker** — compromises or abuses unpinned CI actions,
   runtime CDN assets, upstream container packages, language packages, or
   tool downloads.
5. **Malicious target or untrusted data source** — returns crafted command
   output, logs, service names, filenames, or engagement artifacts that are
   later rendered in a terminal, dashboard, audit report, or shell script.
6. **Network-adjacent attacker** — primarily out of scope for loopback-only
   services, but relevant if an operator overrides a listen address, exposes a
   container service, or forwards a port.

## 5. Existing controls

### harnessd and browser attack surface

- `internal/config.IsLoopbackListenAddr` rejects empty, wildcard, non-IP, and
  non-loopback listen addresses before the server starts.
- `internal/config.LoadOrCreateAuthToken` generates 32 random bytes with
  `crypto/rand`, stores them as a URL-safe token, creates the containing
  directory mode `0700`, writes the token mode `0600` with `O_EXCL`, rejects
  non-regular files, rotates a token whose file is group- or world-readable,
  corrects more restrictive permissions, and never logs the token.
- `internal/api.hostOriginMiddleware` accepts only `127.0.0.1`, `localhost`,
  or `::1` in `Host`, rejects DNS-rebinding-style hostnames, and requires a
  supplied `Origin` to be the exact same loopback authority.
- `internal/api.digestAuthenticator` requires RFC 7616 SHA-256 Digest proof
  of the token as user `operator` on every route, including static assets and
  SSE. Nonces are signed with an ephemeral per-process key, so a replacement
  listener cannot mint one or reuse a nonce issued by a previous harnessd
  process. Restart-invalidated proofs are answered as stale so browsers
  recompute against a fresh nonce instead of prompting again.
- `internal/api.csrfMiddleware` requires `X-Tether-Request: 1` for methods
  other than GET, HEAD, and OPTIONS. CORS is deliberately absent.
- `internal/api.securityHeadersMiddleware` sets a self-only CSP,
  `Referrer-Policy: no-referrer`, `nosniff`, frame denial, and same-origin
  resource policy.
- Dashboard JavaScript, CSS, fonts, Bootstrap, Bootstrap Icons, and Chart.js
  are vendored in `web/vendor/` with upstream versions and SHA-256 hashes;
  the dashboard makes no runtime CDN request.

### Filesystem, containers, and local IPC

- Container images create a stable non-root `operator` uid/gid 1000.
- Runtime invocations use rootless Podman and
  `--userns=keep-id:uid=1000,gid=1000`, so mounted workspace files are
  written as the caller rather than requiring `chmod 777` or other
  world-writable sharing.
- `containerctl` invokes `podman` through explicit Go argument slices and
  mounts one explicit work directory. `toolbox.sh` uses shell arrays and
  explicitly named workflow mounts.
- The herdr client defaults to a per-user socket path instead of predictable
  shared `/tmp/herdr.sock`.
- Audit checks include credential-bearing file permissions, loopback service
  authentication/CORS behavior, container defaults, shell history, keyrings,
  and repository hygiene without printing secret values.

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

- **Loopback exposure (CWE-668):** `harnessd` must never bind a wildcard or
  non-loopback address. Remote access, if ever needed, must be designed as an
  authenticated and encrypted proxy boundary rather than by relaxing this
  invariant.
- **Local daemon authentication (CWE-306):** every `harnessd` route must
  require proof of the operator token. No health, static, debug, metrics, or
  event endpoint may be unauthenticated merely because it is loopback-only.
  The reusable token itself must not be transmitted as a bearer credential to
  whichever process occupies the loopback port.
- **CSRF and DNS rebinding (CWE-352, CWE-346):** mutations must require the
  custom header, cross-origin CORS must remain disabled, `Host` must remain
  loopback-only, and browser `Origin` must match the serving loopback
  authority.
- **Browser content injection (CWE-79):** data rendered into the dashboard
  must be text, not trusted HTML. Runtime assets must remain local and covered
  by the self-only CSP; no CDN URL may be reintroduced.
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
  non-root, use minimal capabilities, receive explicit mounts only, and never
  require world-writable host directories for normal operation.
- **Supply-chain integrity (CWE-829):** CI actions and reusable workflows
  must be commit-pinned with least-privilege tokens. Runtime web dependencies
  must be vendored with version and hash provenance. Container/tool downloads
  must be documented as network-dependent rather than silently trusted.
- **Fail-closed auditing (CWE-636):** audit and security tooling must report
  errors or incomplete evidence as failures rather than clean results.

## 7. Open hardening gaps

These are not accepted risks:

1. Prometheus and node-exporter in the optional observability stack are
   loopback-bound but unauthenticated when the operator starts that stack.
   They should move behind authentication or an unexported container network
   in a dedicated change.
2. `containerctl` still mounts only one `WORK_DIR`; the full five-directory
   workflow contract is implemented by `toolbox.sh`, not the main CLI. This
   is a functionality/security-usability gap because operators may mount a
   broader directory than intended to make workflows convenient.
3. The observability and container build paths rely on upstream package and
   image availability. Pinning and verification should be strengthened as the
   supply-chain design matures.

## 8. Operational guidance

- Do not expose `harnessd` through SSH port forwarding, reverse proxies, or
  firewall rules without a new threat-model update and transport/auth design.
- Do not share or commit `~/.config/tether/dashboard-token`. Rotate it by
  stopping `harnessd`, deleting the file, and restarting the service so a new
  token is generated. `harnessd` also rotates the token automatically when it
  finds the file group- or world-readable.
- Do not weaken file permissions, add broad CORS, or mount `$HOME` or `/`
  into containers for convenience.
- Treat scan suppressions as exceptions requiring precise reasons. A finding
  without a suppression or fix must remain visible; do not create an
  accepted-risk baseline without an explicit operator decision changing this
  document and `SECURITY.md`.
