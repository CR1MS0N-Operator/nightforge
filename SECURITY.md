# Security Policy

## Repository Visibility

**This repository is PUBLIC.** Everything committed to `main` is visible to
anyone with access to the remote. Treat committed content as public:

- No credentials, API keys, tokens, or secrets — ever
- No operational data: running process names, keybinds, file paths,
  hostnames, internal IPs, or engagement details
- Redact anything operator-specific with `[REDACTED - operator-specific]`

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

## Remediation Log

- **2026-08-01** — removed an embedded credential from the local `forgejo`
  remote URL in `.git/config`. No secret content is present in this
  repository; details in [CHANGELOG.md](CHANGELOG.md).

## Network Posture

- `harnessd` requires an exact loopback listen address (**127.0.0.1:9191** by
  default) and refuses wildcard or non-loopback bindings. It is an
  unauthenticated local control plane, so remote access is intentionally not
  supported.
- HTTP middleware rejects non-loopback `Host` headers and cross-site browser
  requests, echoes only loopback CORS origins, requires a custom header on
  state-changing requests, and sets CSP/nosniff/referrer/permissions policy
  headers.
- The Go daemon makes zero external network calls in normal operation (only
  `go-chi/chi/v5` + stdlib).
- Observability is **not started automatically**. Only Prometheus (31745 on
  127.0.0.2) and Grafana (31746 on 127.0.0.1) are published, and both are
  loopback-only; node-exporter stays on the private compose network with no
  host port. The only secret is the Grafana admin password, declared
  `${GRAFANA_ADMIN_PASSWORD:?...}` so compose fails at parse time rather than
  starting with a placeholder credential.
- Trace/LLM telemetry goes to the canonical Langfuse on `127.0.0.1:50598`,
  which runs outside this repository

## Container Security

- Container profiles run through rootless Podman as the image's non-root
  `operator` user with `--userns=keep-id` and `no-new-privileges`.
- Runtime uses bridge networking, drops all capabilities, adds back only
  `NET_RAW` (never `NET_ADMIN`), and mounts only `WORK_DIR` (default: the
  caller's current directory) at `/work:Z`; broader engagement-directory
  mounting is not automatic.
- Builds use the container runtime's isolated bridge networking. The Arch
  base image is digest-pinned; Python dependencies are hash-locked; Go-built
  tools and Ruby gems are exactly pinned (gems are SHA-256 verified);
  cloud_enum is commit-pinned. Pacman is a rolling package source and images
  are rebuilt to receive current signed Arch packages.

## Security audit

- `auditctl` and `local-agent-audit` are read-only and never escalate
- Audit reports name credential locations but never matched secret values;
  keep generated reports out of git
- Host-hardening files under `system/hardening/` are operator-reviewed inputs,
  not changes applied automatically by the installer

## Secure Development

- CI enforces `gofmt`, `go build`, tests (including race), `go vet`,
  `govulncheck`, shell syntax and ShellCheck, security regression tests,
  JavaScript syntax, and a full-history gitleaks scan
- The repository pre-commit hook scans staged blobs for operator-identifying
  material and credential-shaped strings; it is a guardrail, not a substitute
  for review, and can be bypassed with `--no-verify`
- Removed components (`session-tracker`, `dashboard-ctl`, `.claude/`, …) are
  gitignored to prevent accidental reintroduction
- Scripts avoid `eval`/command injection patterns; secrets stay out of
  command lines

## OPSEC Guidelines for Documentation

- Docs must describe the environment generically; never name real running
  processes, bind keybinds, or quote live config paths
- Use the sanitized templates in `docs/archive/` for any handoff content
- If a doc needs to reference something sensitive, write
  `[REDACTED - operator-specific]` and keep the detail out of the repo

## Known Security Considerations

- `dotfiles/` contains personal workstation configuration — review before
  sharing externally
- Deployed dotfiles reflect live desktop state and are operator-owned
- `data/` contains operator telemetry — never commit new entries
- Arch `pacman` packages are rolling rather than reproducibly pinned; package
  signatures are verified and full-system upgrades run during image builds,
  but exact rebuild output is not bit-for-bit reproducible.
- Recon scope filtering is fail-closed for the resolved answers it inspects,
  but downstream scanners resolve hostnames again; use direct in-scope IP
  targets when DNS rebinding/change is in scope for the engagement threat
  model. Nuclei templates are operator-managed and are not pinned by the
  pipelines.
- The dashboard CSP does not allow inline scripts. It still allows inline
  styles because the current Bootstrap/Chart.js UI depends on them; script
  execution remains restricted to self and SRI-pinned jsDelivr assets.
- `opencode` direct npm packages are exact-pinned and auto-update is off, but
  npm transitive dependencies are not independently hash-locked here.
