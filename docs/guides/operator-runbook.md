# NightForge operator runbook

This runbook is the task-oriented path through the workstation. It assumes the
canonical reference documents exist and focuses on safe operating order:
prepare, verify, work, preserve evidence, and review.

NightForge is a single-operator workstation configuration, not a distribution
or a shared control plane. Commands that change the host are explicit; audit
and documentation commands are read-only unless noted.

## Safety boundaries

- Run installation and hardening steps only on the workstation you intend to
  change.
- Never commit engagement data, audit evidence, loot, telemetry, credentials,
  or live operational details.
- Use example targets such as `example.com` or documentation-only networks in
  docs and recordings. Real targets belong only in authorized local engagement
  data.
- Exact operator-specific key bindings are intentionally not duplicated in
  docs. Use Omarchy's live keybinding list on the workstation.

## 1. Prepare the workstation

Review before changing the host:

```bash
git clone https://github.com/CR1MS0N-Operator/nightforge.git
cd nightforge

less profiles/solo-operator.profile
less manifests/base.pacman.txt
less manifests/solo.pacman.txt

./install.sh --profile solo-operator --dry-run
```

If the plan is correct, install packages and create the standard directories:

```bash
./install.sh --profile solo-operator
```

The installer does not deploy dotfiles. Preview and then apply them separately:

```bash
./scripts/apply-dotfiles.sh --dry-run
./scripts/apply-dotfiles.sh
```

Optional container host dependencies are installed only when requested:

```bash
./install.sh --profile solo-operator --with-container --dry-run
```

## 2. Verify the baseline

Use these checks after installation or when pulling a large update:

```bash
git diff --check
go vet ./...
go build ./cmd/harnessd/
bash -n scripts/apply-dotfiles.sh
```

Desktop validation on a live Omarchy session should include:

```bash
hyprctl reload
hyprctl configerrors
systemctl --user status wallpaper-rotate.timer
```

A clean `hyprctl configerrors` result means Hyprland accepted the deployed
configuration. Application behavior still belongs to Omarchy and the individual
applications.

## 3. Start an engagement workspace

Use a neutral example for demonstrations:

```bash
./scripts/engagement/init-engagement.sh demo-engagement example.com
./scripts/tmux-engage.sh demo-engagement
```

The initializer creates or reuses the standard contract:

```text
~/engage/demo-engagement/       working files and scan output
~/loot/demo-engagement/         sensitive artifacts, owner-only
~/notes/demo-engagement/        notes and writeups
~/exploitdev/demo-engagement/   exploit development
```

It also points `~/engage/current` at the active engagement. `current`, `base`,
and `ops` are reserved names. Root overrides are available through the
`NIGHTFORGE_*_ROOT` variables documented in
[the engagement README](../../scripts/engagement/README.md).

## 4. Choose the right execution surface

| Work | Preferred surface | Why |
|---|---|---|
| Host configuration, git, documentation | Host workstation | Version-controlled config and review workflow |
| Web reconnaissance | `web` container profile | Toolchain isolation and repeatable image |
| Reverse engineering | `re` container profile | Native debugging and exploit-development dependencies |
| Active Directory work | `ad` container profile | Kerberos/LDAP/SMB tools grouped together |
| One-off host audit | Host, non-root | `auditctl` needs host visibility but never escalates |
| Long-running services | Per-engagement explicit decision | Nothing service-like is started automatically by default |

Build images before use:

```bash
./modules/container/scripts/container.sh build toolbox
./modules/container/scripts/container.sh build-all
```

Run a profile from the directory that should become `/work`:

```bash
cd ~/engage/demo-engagement
~/.local/share/nightforge/modules/container/scripts/container.sh run web
```

If `NIGHTFORGE_ROOT` is linked as documented, use the checkout path directly
when the symlink is unavailable:

```bash
/path/to/nightforge/modules/container/scripts/container.sh run web
```

The current runtime mounts only that selected directory at `/work:z`. It does
not automatically mount all five standard roots, and it does not pass
`--userns=keep-id`. Treat those as known design gaps, not hidden behavior.

For offline transfer:

```bash
./modules/container/scripts/container.sh export web
./modules/container/scripts/container.sh import offsec-web-0.1.0-<date>.tar
```

## 5. Preserve evidence safely

- Keep sensitive artifacts under the engagement's `loot` tree and preserve
  owner-only permissions.
- Keep notes and writeups in the engagement's `notes` tree or the operator's
  chosen external knowledge system.
- Do not copy evidence into the repository. Repository documentation may use
  sanitized examples only.
- Redact screenshots and recordings before sharing. Hostnames, addresses,
  tokens, client names, command output, and browser state all count as
  sensitive until reviewed.

## 6. Audit and harden in a loop

Run the broad reproducible audit without root:

```bash
go build -o /tmp/auditctl ./cmd/auditctl
/tmp/auditctl --out ~/security-audit/runs --fail-on none
```

For the standard local-agent path, build and use the wrapper:

```bash
go build -o /tmp/local-agent-audit ./cmd/local-agent-audit
/tmp/local-agent-audit
```

Review `~/security-audit/runs/latest.md` and `latest.json` locally. The JSON is
the stable evidence artifact; the Markdown is the human report. Keep both out
of git.

Use `--baseline` on later runs to identify new, resolved, and unchanged
findings. A finding is resolved only when its check actually ran again.

Host-hardening inputs under `system/hardening/` are not applied automatically.
Follow [HOST-HARDENING.md](../security/HOST-HARDENING.md) as an owner-reviewed
runbook, understand each command, and keep generated evidence local.

## 7. Close or pause work

When pausing an engagement:

1. Save notes and evidence in their correct engagement roots.
2. Stop per-engagement services you explicitly started.
3. Inspect running containers before cleanup:

   ```bash
   podman ps -a
   ./modules/container/scripts/container.sh list
   ```

4. Remove only containers or images you intentionally created for the work:
   `./modules/container/scripts/container.sh clean` removes dangling images,
   not a full engagement archive.
5. Leave `~/engage/current` pointing at the active engagement until another
   engagement is initialized; it is an operator convenience, not an archive
   mechanism.

## 8. Troubleshooting quick map

| Symptom | First check |
|---|---|
| Hyprland ignores a config change | `hyprctl configerrors`; confirm dotfiles were deployed with `apply-dotfiles.sh` |
| Dotfiles did not appear in `$HOME` | `scripts/apply-dotfiles.sh --dry-run` and GNU Stow output |
| Container cannot find its base image | Build `toolbox`, then the derived profile |
| Container cannot see expected files | Confirm the caller directory; only that directory becomes `/work` |
| harnessd health endpoint is empty | Check whether `$HOME/local-dashboard/logs/system-health.log` exists locally |
| Audit dependency checks fail offline | Skip `repo.dependencies` or run when advisory databases are reachable |
| Optional metrics stack will not start | Confirm `.env` exists and includes the required Grafana admin password |

See [TROUBLESHOOTING.md](../../TROUBLESHOOTING.md) for detail.

## Recording or sharing preflight

Before a screenshot, recording, or public write-up:

- use a clean demo workspace and example targets only;
- close personal browsers, chat clients, password managers, and terminals with
  live data;
- clear visible command history output and notifications;
- use generic wording for keyboard-driven actions rather than publishing exact
  operator-specific bindings;
- review every frame for hostnames, addresses, tokens, file paths, client
  identifiers, and unexpected browser/tab state;
- keep raw recordings local until the redacted edit is approved.

Use [DEMO-PLAN.md](../DEMO-PLAN.md) for the planned workstation demo structure.
