# Architecture decision records

Architecture decision records (ADRs) capture significant decisions that shape
NightForge. They are short, evidence-linked, and written so a future maintainer
can understand why the repository looks the way it does without reading every
commit.

[docs/DECISIONS.md](../DECISIONS.md) remains the older narrative decision log.
Do not delete its historical entries; when an ADR supersedes one, mark the old
entry and link the ADR.

## Status meanings

| Status | Meaning |
|---|---|
| Accepted | The decision is current and should be followed |
| Superseded | A later ADR replaces it; keep the record for history |
| Deprecated | The decision is no longer recommended, but no replacement ADR exists |
| Proposed | A decision is under discussion and not yet binding |

## Index

| ADR | Decision | Status | Date |
|---|---|---|---|
| [0001](0001-use-omarchy-hyprland-desktop.md) | Use Omarchy/Hyprland as the desktop base | Accepted | 2026-09-03 |
| [0002](0002-use-rootless-container-profiles.md) | Use rootless Podman profiles with explicit runtime mounts | Updated by 0009 | 2026-02-13 |
| [0003](0003-treat-harnessd-tether-as-supporting-legacy.md) | Treat harnessd/TETHER as supporting legacy, not a headline project | Superseded by 0008 | 2026-12-06 |
| [0004](0004-use-read-only-reproducible-security-audit.md) | Use a read-only reproducible security audit pipeline | Accepted | 2026-11-29 |
| [0005](0005-limit-in-repo-observability-to-host-metrics.md) | Limit in-repo observability to operator-started host metrics | Superseded by 0008 | 2026-10-19 |
| [0006](0006-publish-only-opsec-safe-documentation.md) | Publish only OPSEC-safe documentation in the public repo | Accepted | 2026-08-01 |
| [0007](0007-first-party-language-policy.md) | Use Rust for large software and Go for first-party tools | Accepted | 2026-11-01 |
| [0008](0008-retire-tether-and-harnessd.md) | Retire TETHER, `cmd/harnessd`, and experimental Rust `harness/` | Accepted | 2026-12-26 |
| [0009](0009-default-deny-container-capability-packs.md) | Default-deny hardening and UID preservation for container capability packs | Accepted | 2026-12-26 |
| [0010](0010-workstation-vs-agent-dotfiles-boundary.md) | Separate workstation dotfiles from agent-harness dotfiles | Accepted | 2026-12-26 |

Dates record when the decision was made or explicitly documented. Implementation
may have landed later; each ADR links current evidence.

## Writing a new ADR

1. Copy the structure from a recent ADR.
2. Use the next unused number.
3. State one decision, not a bundle of unrelated preferences.
4. Link current executable or documented evidence.
5. Record positive and negative consequences.
6. Update this index and, when applicable, the older decision log.
7. Keep operational details out of the ADR; use placeholders and examples.

An implementation detail that follows directly from an existing decision does
not need its own ADR. A change in boundary, trust posture, platform direction,
or language/runtime choice usually does.
