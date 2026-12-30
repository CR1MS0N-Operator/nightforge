# nightforge — Agent Rules

## Purpose

Minimal, performance-focused, hardened, modular Omarchy/Arch Linux workstation overlay for CR1MS0N-Operator:
- Declarative Host Profile (`system/`)
- Workstation dotfiles (`dotfiles/`, OS/desktop/terminal only — agent-harness dotfiles live in `cr1ms0n-dotfiles` per [ADR 0010](docs/adr/0010-workstation-vs-agent-dotfiles-boundary.md))
- Default-deny rootless Podman Capability Packs (`modules/container/` + `cmd/containerctl`, [ADR 0009](docs/adr/0009-default-deny-container-capability-packs.md))
- Reproducible read-only security audit CLIs (`cmd/auditctl`, `cmd/local-agent-audit`, `cmd/audit-review`)

See [CONTEXT.md](CONTEXT.md) for canonical terminology. Legacy TETHER/`cmd/harnessd` and experimental `harness/` were retired per [ADR 0008](docs/adr/0008-retire-tether-and-harnessd.md); `cr1ms0n-t3th3r` is the single dedicated offsec harness project.

## Language policy (operator rule, decision #289 / #290)

- **Tools and CLIs (`cmd/*`, `internal/*`)**: **Go, standard library only** (zero external modules in `go.mod`).
- **Dotfiles, Host Profile, and thin glue scripts**: declarative config and thin shell wrappers.
- **No Python** in first-party NightForge tooling.

## Agent Architecture (current)

Active harness stack (`ai-lab-vault` #410/#415; Hermes, Devin, and Droid are retired):
**OMP**, **DSH**, **Antigravity**, **Infinitary**, and **Pi**.

Local-model policy (`SCR-1388`):

- **Workshop vs. eval/training:** OMP is the local-model workshop and agentic
  harness for Qwen4 plus free and CPU-only small, decision, audio, and video
  models. Evaluation and training stay in `inference-optimisation`, separate
  from that workshop.
- **Bounded LFM3:** Infinitary and cloud harnesses may call LFM3 only for
  bounded tasks with clear checks and cloud fallback, not for arbitrary tasks.
- **Concurrency & thermals:** Keep local runs within Qwen4 concurrency limits
  (single-slot, `parallel = 1`) and the **91 °C pause, below-80 °C restart**
  thermal rule.

NightForge has no served harness API; `cmd/harnessd` and its routes were
retired per ADR 0008. Do not hardcode model claims in docs; treat routing
claims as unverified until a served routing surface exists.

## Commands

```bash
test -z "$(gofmt -l .)"
go build ./...
go vet ./...
go test -race ./...
go run ./cmd/docscheck
govulncheck ./...
./scripts/apply-dotfiles.sh --check
```

## Repository Layout

```text
cmd/
  auditctl/           read-only host & repo security auditor
  local-agent-audit/  deterministic local-agent provenance diffing
  audit-review/       deterministic small-model audit review runner
  containerctl/       default-deny rootless Podman Capability Pack CLI
internal/
  audit/              shared audit engine and Host Profile checks
modules/container/    rootless Podman Containerfiles (toolbox, web, re, ad)
system/               declarative Host Profile (hardening, sysctl, systemd, uwsm)
dotfiles/             public-safe workstation dotfiles (GNU Stow)
manifests/ profiles/  host package manifests and install.sh profiles
docs/                 operator wiki, guides, security docs, and ADRs
```

## Tracking, Routing & Guardrails

- **Single Beads board:** Canonical task tracking lives in the private vault (`ai-lab-vault/.beads`) with label `repo:nightforge`. Do not initialize repo-local `.beads/`.
- **Live state outranks the record:** Never pin live model IDs, ports, hostnames, or local workstation paths in public docs. Resolve fleet routing live from the private routing matrix.
- **Public-repo OPSEC:** Never commit secrets, hostnames, internal IPs, exact personal keybindings, audit outputs, or loot.
- **Never push** without explicit operator approval; push to `forgejo-local` only (`cr1ms0n-mirror` gates GitHub).
- **Never run sudo/root commands** automatically; hand privileged host commands to the operator with verification steps.
