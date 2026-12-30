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
  artifacts (`*.tar`, `*.log`, `artifacts/`, `data/`)
- RFC1918 private IPv4 ranges appear only in documentation examples
- Session handoffs (`docs/archive/`) are sanitized templates only — never
  commit operational data in handoff notes

## Remediation Log

- **2026-08-01** — removed an embedded credential from the local `forgejo`
  remote URL in `.git/config`. No secret content is present in this
  repository; details in [CHANGELOG.md](CHANGELOG.md).

## Network Posture

- No hosted service or daemon ships in this repository; first-party tools are
  on-demand CLIs.
- The Go module uses the Go standard library only (zero external modules).
- No dashboard port or in-repo observability stack remains after the TETHER
  dashboard and `harnessd` retirement per
  [ADR 0008](docs/adr/0008-retire-tether-and-harnessd.md).
- Trace/LLM telemetry belongs to separately operated infrastructure outside
  this repository; nothing here starts or proxies it.

## Container Security

- Container profiles run through rootless Podman as the image's non-root
  `operator` user; the current CLI does not pass `--userns=keep-id`
- Builds use host networking for package downloads; runtime uses bridge
  networking with added `NET_RAW` and `NET_ADMIN` capabilities only
- Only `WORK_DIR` (default: the caller's current directory) is mounted at
  `/work:z`; broader engagement-directory mounting is not currently automatic

## Security audit

- `auditctl` and `local-agent-audit` are read-only and never escalate
- Audit reports name credential locations but never matched secret values;
  keep generated reports out of git
- Host-hardening files under `system/hardening/` are operator-reviewed inputs,
  not changes applied automatically by the installer

## Secure Development

- CI enforces `go build` + `go vet` and `bash -n` syntax checks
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
