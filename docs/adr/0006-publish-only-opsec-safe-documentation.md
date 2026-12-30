# ADR 0006: Publish only OPSEC-safe documentation in the public repo

- Status: Accepted
- Date: 2026-08-01
- Implementation evidence: [SECURITY.md](../../SECURITY.md), [docs/KEYBINDS.md](../KEYBINDS.md), `.beads/hooks/pre-commit` (operator-private vault path, not tracked here)

## Context

NightForge is a public repository describing an offensive-security workstation.
Documentation is only useful if it is concrete, but concrete operational detail
can expose exactly what an attacker or unintended reader would want: credentials,
hostnames, internal addresses, live process names, engagement data, and personal
workflow shortcuts.

The repository therefore needs a documentation boundary that is stricter than
ordinary internal project documentation.

## Decision

Treat every committed file as public. Documentation must:

- describe the environment generically unless a path is part of the public
  repository contract;
- omit credentials, tokens, live hostnames, internal addresses, engagement
  identifiers, and exact operator-specific key bindings;
- use placeholders such as `<host>`, `<target>`, or `[REDACTED -
  operator-specific]` where a concrete shape is needed;
- use example domains and documentation-only IP ranges in examples;
- point to trusted local sources for exact operator configuration instead of
  copying sensitive detail into docs;
- keep generated audit evidence, telemetry, loot, and session handoff data out
  of git.

Sanitized templates may be committed when they are clearly labeled and contain
no live operational detail.

## Consequences

Positive:

- the repository can remain public without turning documentation into an
  operational exposure inventory;
- readers learn stable contracts instead of fragile machine-specific details;
- demo and screenshot workflows have a clear redaction baseline;
- future docs have a consistent rule for what not to publish.

Negative / cost:

- some runbooks are less copy-pasteable because placeholders require operator
  substitution;
- historical documents may violate the current policy and need deliberate
  cleanup rather than silent rewriting;
- automated pattern scans catch only a narrow set of leaks, so review remains
  necessary.

## Evidence and notes

- The policy is stated in [SECURITY.md](../../SECURITY.md).
- [docs/KEYBINDS.md](../KEYBINDS.md) applies the rule to operator bindings.
- The checked-in hook source at `.beads/hooks/pre-commit` scans staged files
  for several banned patterns, but it is not a complete OPSEC review.
- This ADR governs documentation; it does not authorize publishing sensitive
  details merely because they appear in older files.
