# ADR 0003: Treat harnessd/TETHER as supporting legacy, not a headline project

- Status: Accepted
- Date: 2026-12-06
- Implementation evidence: [cmd/harnessd](../../cmd/harnessd/), [internal/api](../../internal/api/), [scripts/harness](../../scripts/harness/), [docs/REFERENCE.md](../REFERENCE.md)

## Context

The Go `harnessd` dashboard and the TETHER layer model were once presented as
central NightForge direction. The repository still contains the dashboard,
embedded frontend, pipeline scripts, and data contracts, so their operational
behavior must remain documented.

The current operator direction has shifted. NightForge's headline value is the
reproducible workstation, rootless toolchains, desktop configuration, and
security-audit loop. Wider operator projects such as C4, Lantern/ACLGuard,
V3IL, and Azrael Security are separate projects, not bundled NightForge
features.

Presenting TETHER as a current headline would overstate both its implementation
status and its priority.

## Decision

Treat `harnessd`/TETHER as a supporting legacy component:

- document the code that exists and the routes it actually serves;
- do not present the two-stack design tables as implemented coverage;
- do not make TETHER a headline feature in overview or architecture docs;
- do not imply a complete 10-layer platform is running;
- invest in new harnessd surfaces only when a real consumer needs them.

## Consequences

Positive:

- public documentation matches current priority and implementation reality;
- the wider-project boundary is clearer;
- legacy code remains operable instead of being silently undocumented;
- roadmap attention can focus on workstation and audit quality.

Negative / cost:

- historical TETHER design material can confuse readers unless labeled;
- some layer terminology remains in scripts, paths, and data contracts;
- the dashboard may look less prominent despite still being useful locally.

## Evidence and notes

- The actual route list is in `internal/api/routes.go` and mirrored in
  [docs/REFERENCE.md](../REFERENCE.md#api).
- The architectural boundary is stated in
  [ARCHITECTURE.md](../../ARCHITECTURE.md#4-supporting-component-harnessdtether-dashboard).
- The dashboard is loopback-only by default and has no `/metrics` endpoint.
- This ADR does not remove the code; it only governs presentation and investment.
