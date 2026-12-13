# Security Policy

## Repository Visibility

**This repository is PUBLIC.** Everything committed to `main` is visible to
anyone with access to the remote. Treat committed content as public:

- No credentials, API keys, tokens, or secrets — ever
- No operational data: running process names, keybinds, file paths,
  hostnames, internal IPs, or engagement details
- Redact anything operator-specific with `[REDACTED - operator-specific]`

## Security Model

NightForge is intended for operators to adopt and run in their own
environments. It is not a multi-tenant service, but it must not assume that
the workstation is a trusted single-user host. Local processes, other local
users, malicious web pages, untrusted target output, and supply-chain
compromise are in scope.

There are currently **no accepted security risks** and no accepted-risk
secscan baseline. Known gaps must be documented and fixed rather than treated
as inherent workstation risk. The detailed threat model is
[docs/security/THREAT-MODEL.md](docs/security/THREAT-MODEL.md).

## Supported Versions

Rolling-release operator workstation configuration. No versioned releases —
security fixes are applied to the `main` branch.

## Reporting a Vulnerability

For operational security reasons, **do not file public issues** for security
vulnerabilities.

- **GitHub Issues**: tag with the `security` label for low-sensitivity items
- **Direct message**: for sensitive disclosures, reach out via GitHub to
  CR1MS0N-Operator

## OPSEC Commitments

- No hardcoded credentials, API keys, or tokens in this repository
- Secrets use environment-variable references or placeholder values
- `.gitignore` blocks secret-bearing files (`*.env`, `.env.*`) and build
  artifacts (`harnessd`, `nightforged`, `*.tar`, `target/`)
- RFC1918 private IPv4 ranges appear only in documentation examples
- Session handoffs (`docs/archive/`) are sanitized templates only — never
  commit operational data in handoff notes

## Network Posture

- `harnessd` binds `127.0.0.1:9191` by default and refuses a configured
  non-loopback listen address.
- Every dashboard and API route requires RFC 7616 SHA-256 HTTP Digest
  authentication as user `operator`. Digest sends a proof rather than the
  reusable token itself, so a process that temporarily occupies the loopback
  port cannot harvest the token from a browser's cached credentials. Digest
  nonces are signed with an ephemeral per-process key, so a proof captured by
  a replacement listener is useless after `harnessd` restarts. A restart does
  not by itself require another login: the browser is told the proof is stale
  and transparently recomputes one against a fresh nonce. On first start,
  `harnessd` generates a 256-bit token in `~/.config/tether/dashboard-token`;
  the file is mode `0600`, its parent mode `0700`, and the token is never
  written to logs. If the file is found
  group- or world-readable, `harnessd` rotates it before use because another
  local user may already have copied it.
- Requests must use a loopback `Host` (`127.0.0.1`, `localhost`, or `::1`).
  When a browser sends `Origin`, it must exactly match that loopback origin.
  Cross-origin CORS access is not enabled.
- State-changing API routes additionally require the custom
  `X-Tether-Request: 1` header, which a cross-origin browser page cannot add
  without a CORS preflight.
- The dashboard serves only embedded local assets; it does not load scripts,
  styles, fonts, or images from a CDN. Responses include a restrictive
  Content-Security-Policy and standard browser hardening headers.
- Go daemon dependencies are limited to `go-chi/chi/v5` plus the standard
  library.
- The optional observability stack is operator-started and loopback-bound.
  Grafana requires an operator-provided admin password; compose fails at
  parse time when it is unset. Prometheus and node-exporter are loopback-only
  but unauthenticated, so their metrics are visible to other local users when
  the operator starts the stack. That open hardening gap is not an accepted
  risk.

## Container Security

- Container profiles run through rootless Podman as the image's non-root
  `operator` user. The image assigns stable uid/gid 1000 and runtime commands
  use `--userns=keep-id:uid=1000,gid=1000`, so files written in mounted
  workspaces remain owned by the calling host user rather than requiring
  world-writable directories.
- `containerctl` mounts only `WORK_DIR` (default: the caller's current
  directory) at `/work:z`; broader engagement-directory mounting is not
  automatic. The interactive `toolbox.sh` profile explicitly mounts the five
  workflow roots it documents.
- Builds use host networking for package downloads; runtime uses bridge or
  pasta networking with added `NET_RAW` and `NET_ADMIN` capabilities only.
- Container builds download upstream operating-system packages, language
  packages, Go-built tools, and GitHub sources. Export/import is the supported
  offline transfer path, but upstream supply-chain integrity remains a threat
  model boundary.

## Security Audit

- `auditctl` and `local-agent-audit` are read-only and never escalate.
- Audit reports name credential locations but never matched secret values;
  keep generated reports out of git.
- The dashboard token path is part of the repository file-permission audit.
- Host-hardening files under `system/hardening/` are operator-reviewed inputs,
  not changes applied automatically by the installer.

## Secure Development

- CI enforces `go build`, `go test`, `go vet`, `govulncheck`, and `bash -n`
  syntax checks.
- The deterministic `secscan` workflow runs on pushes and pull requests with
  `.security/secscan.json`; findings at medium severity and above fail the
  scan. There is no accepted-risk baseline. See
  [docs/security/SECSCAN.md](docs/security/SECSCAN.md) for local use and
  triage rules.
- GitHub Actions are pinned to full commit SHAs and workflows declare
  `contents: read` unless a job explicitly needs more.
- Removed components (`session-tracker`, `dashboard-ctl`, `.claude/`, …) are
  gitignored to prevent accidental reintroduction.
- Scripts avoid `eval`/command injection patterns; secrets stay out of
  command lines.

## OPSEC Guidelines for Documentation

- Docs must describe the environment generically; never name real running
  processes, bind keybinds, or quote live config paths.
- Use the sanitized templates in `docs/archive/` for any handoff content.
- If a doc needs to reference something sensitive, write
  `[REDACTED - operator-specific]` and keep the detail out of the repo.

## Known Security Considerations

- `dotfiles/` contains personal workstation configuration — review before
  sharing externally.
- Deployed dotfiles reflect live desktop state and are operator-owned.
- `data/` contains operator telemetry — never commit new entries.
- Local processes running as the same operating-system user can read that
  user's files, including the dashboard token. The token primarily protects
  against browser-based attacks and other local users; it is not a boundary
  against malware already running as the operator.

## Remediation Log

- **2026-08-01** — removed an embedded credential from the local `forgejo`
  remote URL in `.git/config`. No secret content is present in this
  repository; details in [CHANGELOG.md](CHANGELOG.md).
