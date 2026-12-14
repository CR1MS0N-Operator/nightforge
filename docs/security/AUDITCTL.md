# auditctl — reproducible host and repository security audit

`auditctl` (`cmd/auditctl`, checks in `internal/audit`) runs the NightForge deep
system audit and the repository audit in one read-only pass, without root, and
writes the result as JSON evidence plus a Markdown report. Every run on the same
machine produces the same checks in the same order, so two reports can be diffed.
It replaces the ad-hoc audit scripts and one-off agent sessions behind earlier
reports; `scripts/audit/*.sh` stay until they are retired.

Standard library only. Host checks touch the network only for the loopback probes; the dependency checks call govulncheck, cargo-audit and npm audit, which fetch advisory databases (skip them offline with `--skip repo.dependencies`).

## Install

```bash
go install github.com/CR1MS0N-Operator/nightforge/cmd/auditctl@latest   # needs read access to the repo
# or, from a checkout:
go build -o ~/.local/bin/auditctl ./cmd/auditctl/
```

For the local-agent split, install `cmd/local-agent-audit` the same way; it is a
thin Go wrapper around `auditctl`.

## Run

```bash
auditctl --list                                    # every check and the audit item it covers
auditctl --repos-under ~/Projects --out ~/security-audit/runs
auditctl --out ~/security-audit/runs --repos-under ~/Projects \
         --baseline ~/security-audit/runs/latest.json   # what changed since last run
auditctl --only system --format md                 # host only, Markdown to stdout
auditctl --repos ~/Projects/c4 --only repo --format json
```

| Flag | Meaning |
|---|---|
| `--repos a,b` / `--repos-under dir` | repositories to audit (each git repo directly inside `dir`) |
| `--only` / `--skip` | check ids (`sys.sshd`) or categories (`system`, `repo`) |
| `--out dir` | writes `audit-<UTC>.json/.md`, `latest.json/.md` (and `diff-<UTC>.json` plus `baseline-<UTC>.json` with `--baseline`), mode 0600 |
| `--format md\|json` | stdout format when `--out` is not set |
| `--min-severity` | lowest severity shown in Markdown (JSON always has everything) |
| `--fail-on high` | exit 1 when a finding reaches this severity; `none` always exits 0 |
| `--probe name=url,...` | loopback endpoints to probe instead of the NightForge defaults |
| `--home` | home directory to audit (default: yours) |
| `--provenance json-or-file` | record who ran the audit and with what model/prompt/seed; embedded in the report and copied to `provenance.json` in `--out` |
| `--timeout` | timeout for each external command (default 15s; dependency scanners have a longer internal bound) |
| `--version` | print the auditctl version |

Exit status: 0 clean, 1 a finding at or above `--fail-on`, 2 usage error.

## Local-agent wrapper

`local-agent-audit` (`cmd/local-agent-audit`) is the standard entry point for a
local agent. It refuses to run as root, uses `~/security-audit/runs` (override
with `SECURITY_AUDIT_OUT`), audits repositories directly under `~/Projects` when
that directory exists (override with `SECURITY_AUDIT_REPOS_UNDER`), and passes
`--fail-on none` so evidence collection does not stop on findings. It adds
`--baseline latest.json` automatically when a previous report exists.

### Provenance and reproducibility

Every wrapper run records who ran it and with what, so a report can be tied
back to the exact pipeline that produced it. The wrapper assembles a
`provenance` record and hands it to auditctl, which embeds it in the report
JSON and writes `provenance.json` into the run directory. Fields come from
flags or `SECURITY_AUDIT_*` environment variables (flags win):

| Field | Flag | Environment |
|---|---|---|
| pipeline kind (`auditctl`, `deep-dive`) | `--kind` | `SECURITY_AUDIT_KIND` |
| pinned model | `--model` | `SECURITY_AUDIT_MODEL` |
| pinned model seed/temperature | `--model-seed` | `SECURITY_AUDIT_MODEL_SEED` |
| fixed prompt template | `--prompt-file` | `SECURITY_AUDIT_PROMPT_FILE` |
| collector/reviewer role labels | `--collector`, `--reviewer` | `SECURITY_AUDIT_COLLECTOR`, `SECURITY_AUDIT_REVIEWER` |

`--archive-reviewer FILE` is a flag-only mode: it files `FILE` as
`reviewer-<run-id>.md` next to the evidence `latest.json` names, without
re-running the audit. The run id comes from `latest.json` itself
(`provenance.run_id`, else `started_at`); only when `latest.json` is missing
or unreadable does it fall back to the newest timestamped evidence file, and
an existing review file is never overwritten.

The wrapper passes provenance to auditctl inline before the audit starts, so
overlapping runs cannot cross inputs. auditctl then stamps its own version
and the run id derived from the report's start time, so the timestamped JSON,
`latest.json` and `provenance.json` always carry the same record. The wrapper
also records the revision the binary was built from (Go build info, not the
live checkout's HEAD), the wrapper version, a run id, and the SHA-256 of the
prompt file when one is given. `--reviewer-report FILE` copies a reviewer
model's narrative report into the run directory when `latest.json` is evidence
published by that same run. Evidence publication is the gate, not auditctl's
exit status: a nonzero exit can still leave valid newly published evidence,
while an audit that exits before publishing leaves earlier reviewer files
untouched. An unreadable `--prompt-file` is a loud warning, not a silent hash
loss. A plain `auditctl --out` run removes a stale `provenance.json` so it
never sits beside evidence it did not produce.

To make a run reproducible, pin the model and seed, point `--prompt-file` at
the canonical template the operator maintains under `~/security-audit/` (this
repo ships no template), and record the same values every run.
`auditctl` itself is deterministic: same machine, same checks, same order.

Two layers exist on purpose, and `runs/` is the auditctl layer only:

- **Broad sweep (this tool):** `auditctl` / `local-agent-audit`, reproducible,
  weekly or on demand. Deterministic checks, JSON evidence, baseline diffs.
- **Targeted deep-dives:** hand-written prompt rounds against one class at a
  time, with live proof-of-concept where the operator allows it. They are
  ad-hoc, not reproducible, and their reports live loose in
  `~/security-audit/` — index them in `AUDIT-LOG.md`, not in `runs/`.

The intended split is a collector model running only this read-only command, a
reviewer model assessing `latest.md` and `latest.json`, and the operator running
the report's read-only **Needs root** commands. The LUKS header backup is a
separate optional write, not part of the read-only audit. The skill at
`.agents/skills/security-audit/SKILL.md` carries the same workflow for agents.

## Small-model review (`audit-review`)

`audit-review` turns one auditctl run into a review a 2B-class local model can
do at the same quality as a large one. Everything except the per-finding
judgement is deterministic Go:

| Step | What it does |
|---|---|
| `kit` | Reads `latest.json` (and `diff-<run-id>.json` when present) and writes `review-<run-id>/`: `manifest.json`, the embedded `prompt.md`, and `chunk-NNN.txt` files of at most `--chunk` (default 12) findings from one check and target. Each finding gets a stable id (`F0001`…) and, when its path is a test/fixture (or, inside a repository, documentation) path, a deterministic `hint:` line: a credential match there is labeled UNVERIFIED, because the evidence never shows the value and a path alone cannot prove it is a dummy. Remediation text is kept for the report but never sent to the model. Same input gives byte-identical kits; an existing kit is never overwritten. |
| `label` | Sends each chunk, with the kit's own `prompt.md` (verified against the manifest hash), to an OpenAI-compatible `/chat/completions` endpoint with temperature 0, `top_p` 1 and a pinned `--seed`, parses one `F0001 \| LABEL \| reason` line per finding, re-asks for each skipped id one finding at a time, and writes `labels-<model>-s<seed>.json`. Raw replies are cached in `raw-<model>-s<seed>-<settings-hash>/` (model, seed, endpoint, token limit, prompt) and reused, so an interrupted run resumes and a rerun replaces the label set. Chunk hashes are checked against the manifest. Redirects are refused; non-loopback endpoints need `--allow-remote` and https. |
| `assemble` | Writes `reviewer-report-<model>-s<seed>.md`, first line `<!-- audit-run-id: … -->` (which `--archive-reviewer` checks against `latest.json`): provenance, label × severity summary, coverage matrix over every check `auditctl` knows, class exhaustion with skip reasons, new and resolved items from the diff, critical/high and medium tables with labels and reasons, aggregated low/info, unlabeled findings, proposed fixes grouped by fix, and the Needs root commands. It refuses a label set made from a different report or prompt. |
| `score` | Compares two label sets by finding key and occurrence (repeated findings pair one to one), leaving findings either side did not label out of agreement: agreement, Cohen's kappa, per-severity agreement, confusion matrix, and every critical/high disagreement. |

Environment: `SECURITY_AUDIT_OUT`, `SECURITY_AUDIT_LLM_URL`,
`SECURITY_AUDIT_LLM_KEY_FILE`, `SECURITY_AUDIT_MODEL`,
`SECURITY_AUDIT_MODEL_SEED`. The key file must be owner-only in a directory
another local user cannot write; put credentials there rather than in the
endpoint URL. `label` and `assemble` exit 1 when any finding is
left unlabeled; the report still lists it as UNVERIFIED.

## What it checks

System (once per host): secret-bearing files and permissions (S1, S2, S8, S9),
plaintext tokens in the home directory, agent/MCP config permissions, SSH keys,
agent and known_hosts, effective sshd config and unit failure reason, firewall
(ufw/nftables), shell history, keyring, auth and CORS on loopback services
(harness, Langfuse, Prometheus, Grafana, node-exporter), container stack
defaults and resource limits, CPU vulnerability mitigations, fwupd, kernel
command line, sysctl, AppArmor/auditd/USBGuard/AIDE/arch-audit/Tetragon/bubblewrap,
and pending package and CVE updates.

Repository (once per repo): credentials in tracked files and in the last 2000
commits, `.gitignore` coverage, file modes, credentials in remotes, GitHub
Actions hardening (pinning, `pull_request_target`, script injection, token
permissions), Dockerfile/compose hardening, dependency CVEs (govulncheck,
cargo-audit, npm audit when installed) and SECURITY.md/Dependabot.

A check whose tool or file is missing reports `skip` with the reason, never a
silent pass.

## Secrets are never written

Credential checks record the rule name, file and line number only — never the
matched value. Values that are environment references (`${VAR}`), paths,
placeholders or low-entropy identifiers are ignored. The reports still name where
credentials live, so `--out` writes them owner-only; do not commit them.

## Root-only checks

`auditctl` never escalates. Every report ends with a **Needs root** section
(`root_commands` in JSON): `/boot` and bootloader, `crypttab`, LUKS header,
`sudoers.d`, polkit rules, AppArmor profiles, auditd rules, setuid binaries,
firewall rules, listening sockets, effective sshd config, and Tailscale lock and
prefs. Each entry has the command and what to look for. All are read-only except
the clearly marked LUKS header backup.

## JSON schema

`schema_version` is bumped on any incompatible change. Top level: `tool`,
`schema_version`, `started_at`, `finished_at`, `host`, `home`, `repos`,
`results[]` (`id`, `title`, `category`, `target`, `status`
pass|fail|skip|error, `summary`, `findings[]`, `evidence[]`, `duration_ms`),
`counts` per severity, `root_commands[]`. A finding is `severity`
(info|low|medium|high|critical), `title`, `location`, `detail`, `remediation`.
`--baseline` matches findings on check, target, title and location. With `--out`,
a baseline run also writes `baseline-<UTC>.json`, the exact baseline copy the
saved diff references.

## Adding a check

Add a function `func(e *Env, r *Result)` to `internal/audit/system.go` or
`repo.go`, register it in `systemChecks()`/`repoChecks()` with a stable id, and
add a case to `audit_test.go`. Use `e.cmdOut` (timeout, no shell) for external
commands, `r.skip` when the input is absent, and never put a secret value in a
finding.
