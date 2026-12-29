---
name: security-audit
description: Run the reproducible NightForge deep system and repository security audit with auditctl, compare it with the last run, and report the findings plus the root-only commands. Use when asked to audit, re-audit or harden a workstation or a set of repositories, re-check earlier audit items (S1-S9), produce audit evidence, or run the local-agent audit split.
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
   - the **Needs root** read-only commands, for the operator to run by hand
     (the LUKS header backup is a separate optional write, not part of the audit).
4. Keep the JSON: it is the evidence. Never paste a report into a public place;
   it names where credentials live.

## Local-agent run (canonical pipeline)

`local-agent-audit` (`cmd/local-agent-audit`) is the canonical local workflow.
The older hand-written `DROID-PROMPT-*.md` deep-dive rounds are retired as the
default; use them only when the operator asks for a targeted class deep-dive,
and record `--kind deep-dive` so the run is distinguishable in `runs/`.

Build or install it with `auditctl`:
`go build -o ~/.local/bin/local-agent-audit ./cmd/local-agent-audit/` or
`go install github.com/CR1MS0N-Operator/nightforge/cmd/local-agent-audit@latest`.
It runs `auditctl` as the operator's user, refuses root, writes under
`~/security-audit/runs`, and compares against `latest.json` when one exists.

### Deterministic run requirements

A local-model run is only reproducible when these are pinned every time:

- **Fixed prompt template:** pass `--prompt-file` pointing at the canonical
  template the operator maintains under `~/security-audit/` (the skill ships
  none). The wrapper records its SHA-256 and warns loudly if the file cannot
  be read — a run without a readable template is not reproducible.
- **Pinned model and seed:** pass `--model` and `--model-seed` (or set
  `SECURITY_AUDIT_MODEL` / `SECURITY_AUDIT_MODEL_SEED`). Do not let the agent
  pick a different model between runs.
- **Recorded provenance:** every run writes `provenance.json` next to
  `latest.json` with kind, model, seed, prompt hash, nightforge revision and
  tool versions. Keep it with the evidence; do not edit it.
- **Same scope:** same `--repos-under` / `SECURITY_AUDIT_REPOS_UNDER` and same
  baseline handling as the previous run.

### Split the work by role

- **Collector model:** run `local-agent-audit` with the pinned flags, then read
  `latest.md` and `latest.json` only enough to confirm the run completed and to
  list skipped or errored checks. Do not run root commands, change files, or
  remediate.
- **Reviewer model:** for a small local model (LFM3, Qwen-class), use
  `audit-review` below instead of reading the evidence freehand. For a larger
  model reviewing by hand: audit the JSON and Markdown evidence, rank confirmed
  findings, separate new and resolved items, and write the owner-facing
  report. It may propose fixes but must not apply them. Its report must:
  - label every finding **CONFIRMED**, **UNVERIFIED** or **CLEAN** with the
    evidence that justifies the label;
  - include a coverage matrix (which checks/areas were reviewed and their
    disposition);
  - state class exhaustion — which audit classes were fully covered and which
    were not reached;
  - re-verify prior-round findings after system updates before carrying them
    forward (the persistence pattern from the Omarchy rounds).
- **Operator:** run the read-only commands in **Needs root** and approve any
  change. Do not run the LUKS header backup unless the operator separately asks
  for that write; it is not part of the read-only audit.

After the reviewer writes its report, file it into the run directory so the
narrative lives next to the evidence (no re-run). `--archive-reviewer` binds
the report to the run `latest.json` names and refuses to overwrite an
existing review:

```bash
local-agent-audit --archive-reviewer ~/security-audit/reviewer-report.md
```

### Small-model review (`audit-review`)

A run's evidence (hundreds of KB) does not fit a small model's context, and a
small model cannot reliably build a coverage matrix. `audit-review`
(`cmd/audit-review`) does all of that in Go and asks the model one thing per
finding: CONFIRMED, UNVERIFIED or CLEAN, with a short reason. The prompt is
embedded in the binary, so its hash is fixed per release.

```bash
go build -o ~/.local/bin/audit-review ./cmd/audit-review/
audit-review kit                                 # runs/latest.json -> runs/review-<run-id>/
audit-review label --kit ~/security-audit/runs/review-<run-id> \
                   --model local-smol --seed 0   # one request per chunk, temperature 0
audit-review assemble --kit ~/security-audit/runs/review-<run-id>
local-agent-audit --archive-reviewer ~/security-audit/runs/review-<run-id>/reviewer-report-local-smol-s0.md
```

- `label` reads the endpoint from `SECURITY_AUDIT_LLM_URL` (default the direct
  local lane, `http://127.0.0.1:12434/v1`, rather than `agent-lake-proxy` on
  `:12435/v1` so audit evidence naming credential locations is not persisted to
  the Agent Lake trace store; override `SECURITY_AUDIT_LLM_URL` to opt in), the
  key from `SECURITY_AUDIT_LLM_KEY_FILE`, refuses a non-loopback endpoint unless
  `--allow-remote` is given (and then only over https), and never follows a
  redirect.
- `hint:` lines are computed in Go and name the label: a credential match in a
  test, fixture or repo documentation path is UNVERIFIED, because the evidence
  never shows the value. A path alone never makes a match CLEAN.
- `label` always sends the kit's own `prompt.md` after checking its hash, so a
  newer binary resuming an older kit cannot mix prompts.
- It re-asks for each finding the model skipped, one finding per request;
  anything still unlabeled is listed as UNVERIFIED under **Unlabeled** and
  `label`/`assemble` exit 1. Do not hand-edit labels into the JSON: re-run
  `label`; it reuses the cached replies in `raw-<model>-s<seed>-<settings>/`
  (keyed by model, seed, endpoint, token limit and prompt) and replaces the
  label set and report.
- The report starts with `<!-- audit-run-id: … -->`; `--archive-reviewer`
  refuses it unless that matches the run in `latest.json`, so a review of an
  older kit is never filed under a newer audit.
- To measure a model, label the same kit with two models and run
  `audit-review score --labels labels-A-s0.json --reference labels-B-s0.json`.
  Findings either side left unlabeled are counted apart, not as agreement.

Keep the evidence local: the reviewer role is for the local model, not a hosted
API. Model names and endpoints stay out of the skill; the live agent routing
table decides which local model fills each role. If a role is unavailable, stop
after collection and hand the report paths to the operator rather than letting
the collector model improvise privileged or mutating steps.

## Rules

- Read-only. Do not apply a remediation as part of an audit; propose it.
- Do not run the root commands yourself unless the operator asks; they are listed
  for them.
- Never print, copy or commit a credential the audit points at. Rotate, don't quote.
- A new check goes into `internal/audit` with a test, not into a side script, so
  the next run picks it up for everyone.
