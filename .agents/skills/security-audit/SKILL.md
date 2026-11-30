---
name: security-audit
description: Run the reproducible NightForge deep system and repository security audit with auditctl, compare it with the last run, and report the findings plus the root-only commands. Use when asked to audit, re-audit or harden a workstation or a set of repositories, re-check earlier audit items (S1-S9), or produce audit evidence.
---

# Security audit (auditctl)

`auditctl` is the single way to run the audit, so every agent and every person
gets the same checks and comparable evidence. Full reference:
`docs/security/AUDITCTL.md`.

## Steps

1. Build or install it: `go build -o ~/.local/bin/auditctl ./cmd/auditctl/` in a
   nightforge checkout, or `go install github.com/CR1MS0N-Operator/nightforge/cmd/auditctl@latest`.
2. Run it as the operator's user, never with sudo:
   ```bash
   auditctl --repos-under ~/Projects --out ~/security-audit/runs \
            --baseline ~/security-audit/runs/latest.json --fail-on none
   ```
   Drop `--baseline` on the first run. Add `--repos path,...` for repositories
   outside `~/Projects`.
3. Read `~/security-audit/runs/latest.md`. Report, in this order:
   - critical and high findings, each with its fix;
   - what is new and what is resolved since the baseline;
   - checks that were skipped or errored, as **not run** with the reason;
   - the **Needs root** commands, for the operator to run by hand.
4. Keep the JSON: it is the evidence. Never paste a report into a public place;
   it names where credentials live.

## Rules

- Read-only. Do not apply a remediation as part of an audit; propose it.
- Do not run the root commands yourself unless the operator asks; they are listed
  for them.
- Never print, copy or commit a credential the audit points at. Rotate, don't quote.
- A new check goes into `internal/audit` with a test, not into a side script, so
  the next run picks it up for everyone.
