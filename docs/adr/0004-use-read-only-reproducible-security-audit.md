# ADR 0004: Use a read-only reproducible security audit pipeline

- Status: Accepted
- Date: 2026-11-29
- Implementation evidence: [cmd/auditctl](../../cmd/auditctl/), [cmd/local-agent-audit](../../cmd/local-agent-audit/), [internal/audit](../../internal/audit/), [docs/security/AUDITCTL.md](../security/AUDITCTL.md)

## Context

Earlier host and repository security audit work was distributed across shell
scripts, one-off reports, and agent sessions. That made repeatability weak:
two runs were hard to compare, evidence ownership was inconsistent, and a
reviewer could not always tell which pipeline produced a report.

Security auditing also handles sensitive information. A tool that prints or
stores matched credential values would create a new risk while trying to reduce
existing risk.

## Decision

Use `auditctl` as the standard broad security sweep:

- run as a non-root user and never escalate;
- audit host and repository posture in deterministic check order;
- write JSON evidence plus a Markdown report;
- record rule names, file locations, and line numbers for credential findings,
  never matched secret values;
- support stable baseline diffs so resolved findings are meaningful;
- list root-only inspection commands for the operator instead of executing
  them.

Use `local-agent-audit` as the standard local-agent wrapper:

- refuse root;
- use deterministic output locations;
- attach provenance such as pipeline kind, model, seed, prompt hash, collector,
  reviewer, wrapper version, and run id;
- publish reviewer reports only against evidence produced by the same run;
- use `--fail-on none` so evidence collection does not stop at the first severe
  finding.

The broad reproducible sweep and ad-hoc deep-dive reviews are separate layers;
deep-dive reports do not belong in the deterministic `runs/` evidence layout.

## Consequences

Positive:

- audit output can be diffed over time;
- local-agent runs are attributable to a specific pipeline and prompt state;
- secret values are not copied into audit reports;
- root-level actions remain explicit operator decisions;
- findings can be tracked as stable identities rather than prose similarities.

Negative / cost:

- deterministic checks cannot replace targeted manual review;
- dependency scans may need network access for advisory databases;
- reports still identify sensitive locations and must remain owner-only;
- provenance is useful only when operators consistently pin model/prompt data.

## Evidence and notes

- The command surface is implemented in `cmd/auditctl/main.go`.
- Wrapper behavior is implemented in `cmd/local-agent-audit/main.go` and
  covered by tests.
- The full operator workflow is documented in
  [docs/security/AUDITCTL.md](../security/AUDITCTL.md).
- Hardening actions are separate manual inputs under `system/hardening/`.
