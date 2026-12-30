---
status: accepted
---

# 0008: Retire TETHER, `cmd/harnessd`, and experimental Rust `harness/`

NightForge previously carried the Go `cmd/harnessd` TETHER dashboard, supporting pipeline scripts (`scripts/harness/`, `cmd/token-rollup/`), and an experimental Rust `harness/` (`gn`) crate alongside its workstation and auditing tools. We deleted the entire TETHER and `harness/` subtree from NightForge (superseding ADR 0003's legacy-maintenance posture) because `cr1ms0n-t3th3r` is now the single dedicated offsec harness project, leaving NightForge focused exclusively on the minimal hardened workstation, rootless capability packs, and host/agent auditing with zero third-party Go dependencies.

## Considered Options

- **Keep `cmd/harnessd` in maintenance mode (ADR 0003):** Continues paying CI, security-scan, Dependabot (`chi/v5`, Cargo crates), and documentation maintenance cost for code with no active consumer.
- **Port `cmd/harnessd` to Rust inside NightForge (`nightforge-4i1`):** Duplicates `cr1ms0n-t3th3r` and violates NightForge's minimal workstation boundary.

## Consequences

- NightForge's Go module drops `github.com/go-chi/chi/v5` and becomes 100% Go standard library (`auditctl`, `local-agent-audit`, `audit-review`, `containerctl`).
- Historical 10-layer research and operational notes (`10-Stack/`, `80-Operations/`, `10-layer-stack/`) were migrated to the private operator vault (`ai-lab-vault`) before removal from this public repository.
