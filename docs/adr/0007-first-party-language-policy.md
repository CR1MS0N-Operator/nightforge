# ADR 0007: Use Rust for large software and Go for first-party tools

- Status: Accepted
- Date: 2026-11-01
- Implementation evidence: [AGENTS.md](../../AGENTS.md), [cmd](../../cmd/)

## Context

NightForge and the surrounding operator environment had accumulated shell glue,
Go utilities, a Go dashboard, and early Rust experimentation. Without a policy,
each new tool could choose a language by habit, creating inconsistent build,
packaging, and maintenance requirements.

The operator established a broader language policy in decision #289 and a
scoped browser-UI exception in decision #290. NightForge records the decision
here because the repository contains both first-party tools and experimental
long-lived software.

## Decision

For first-party software in this repository:

- use **Rust** for big projects, services, long-lived programs, and substantial
  internal logic;
- use **Go, standard library first**, for first-party CLIs, gates, helpers, and
  tool-style software;
- use **C/C++** only when a measurement shows a drastic difference;
- use TypeScript only for browser UI when a browser application genuinely needs
  a framework; TypeScript/Node backends are outside the exception;
- treat existing thin shell glue as operator glue, not new software direction.

Static/content sites are content, not software. Existing Go software predates
the policy and is not rewritten merely to satisfy it.

## Consequences

Positive:

- new implementation choices are consistent across the operator ecosystem;
- small tools keep fast compile/test loops and low dependency weight;
- larger experimental software has a clearer path toward Rust;
- documentation can explain why Go CLIs and the Rust GN harness coexist.

Negative / cost:

- the repository currently contains mixed languages for historical reasons;
- small Go utilities may eventually need re-evaluation if they grow into
  long-lived services;
- shell glue still requires careful review because it is operationally important
  even when it is not classified as software.

## Evidence and notes

- The authoritative operator-facing statement is in [AGENTS.md](../../AGENTS.md).
- Go tools include `containerctl`, `auditctl`, `local-agent-audit`,
  `audit-review`, and the theme tools.
- The experimental Rust GN harness lived in `harness/`; it was retired per
  [ADR 0008](0008-retire-tether-and-harnessd.md).
- `harnessd` and `token-rollup` predated the policy and were retired by
  ADR 0008 without being rewritten.
