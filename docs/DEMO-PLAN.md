# NightForge workstation demo plan

Purpose: a short, public-safe demo video that shows what NightForge is and why
it matters without exposing real operator state.

Target length: **5-6 minutes**. Audience: technical reviewers, collaborators,
and future operators evaluating the repository.

This is a shot list and production plan, not a recording script to read
word-for-word.

## Production constraints

- Record in a clean demo workspace, not the operator's live engagement state.
- Use `example.com`, `demo-engagement`, and documentation-only network examples.
- Do not show real hostnames, internal addresses, client names, tokens, command
  history, browser sessions, notifications, or engagement artifacts.
- Do not publish exact operator-specific key bindings. Narrate actions
  generically ("open the capture menu", "switch workspace") or use visible UI.
- Prefer terminal output that is deterministic and rehearsed. Long builds should
  be pre-completed and shown through `list`/version output rather than recorded
  in real time.
- Raw footage stays local until the redacted edit is reviewed.

## Pre-flight checklist

1. Update the checkout to the intended demo revision.
2. Create a clean demo home or scrubbed demo profile where practical.
3. Close browsers, chat applications, password managers, note applications,
   and unrelated terminals.
4. Disable notifications and screen-sharing prompts.
5. Clear scrollback in every terminal used on camera.
6. Prepare demo directories with no real evidence:

   ```bash
   ./scripts/engagement/init-engagement.sh demo-engagement example.com
   ```

7. Pre-build container images if they will be shown:

   ```bash
   ./modules/container/scripts/container.sh build-all
   ./modules/container/scripts/container.sh list
   ```

8. Confirm docs render correctly on GitHub or a local Markdown preview.
9. Run a final frame-by-frame OPSEC review after editing.

## Narrative arc

**NightForge is a reproducible operator workstation: inspectable desktop
configuration, isolated security toolchains, structured engagement workspaces,
and evidence-first auditing. It is not a random collection of dotfiles.**

## Shot list

| Time | Scene | Show | Narration goal |
|---:|---|---|---|
| 0:00-0:20 | Cold open | `README.md` hero banner and one-line positioning | Establish "operator workstation" and reproducibility immediately. |
| 0:20-0:45 | Documentation system | `docs/README.md` index, then the architecture diagram | Show that the project is navigable, professional, and explicit about current vs legacy state. |
| 0:45-1:20 | Install boundary | Terminal with `./install.sh --profile solo-operator --dry-run` output | Emphasize review-before-change: packages, directories, and root link are visible before anything is installed. |
| 1:20-1:50 | Dotfile deployment | `./scripts/apply-dotfiles.sh --dry-run`, then a brief view of source packages | Show that dotfiles are version-controlled and deployed through one GNU Stow path. |
| 1:50-2:25 | Desktop and terminal | Omarchy desktop, NightForge theme, a clean terminal startup | Demonstrate the polished operator environment without exposing live personal configuration or exact custom shortcuts. |
| 2:25-3:05 | Engagement workspace | `init-engagement.sh` output, directory tree, `tmux-engage.sh` workspace | Show the repeatable engagement contract: work, loot, notes, exploit development, and active-engagement pointer. |
| 3:05-3:50 | Container toolchain | `container.sh list`, then launch the `web` profile from the demo engagement directory | Show isolation and the explicit `/work` boundary. Use help/version commands inside the container rather than scanning a real target. |
| 3:50-4:35 | Audit loop | `auditctl --list`, a short redacted sample of `latest.md`, and the "Needs root" concept | Show evidence-first auditing: read-only, non-root, reproducible, and safe by design. |
| 4:35-5:10 | Architecture boundary | System-context diagram and wider-project box | Explain that C4, Lantern/ACLGuard, V3IL, and Azrael are separate operator projects; NightForge is the workstation substrate. |
| 5:10-5:40 | Close | README links: install, architecture, security, roadmap | End with the invitation: inspect the repo, run dry-run first, read the docs. |

## Detailed capture notes

### Scene 1 — cold open

Visual:

- repository README in browser or Markdown preview;
- banner visible;
- no unrelated tabs.

Possible narration:

> NightForge is a single-operator Arch and Omarchy workstation repository. It
> makes the desktop, toolchains, engagement layout, and audit loop inspectable
> instead of leaving them as one-off machine state.

### Scene 2 — documentation system

Visual:

- open `docs/README.md`;
- scroll only enough to show the canonical map;
- open the architecture SVG in a clean viewer.

Possible narration:

> The documentation is treated as part of the control plane: canonical docs,
> decision records, roadmap, runbooks, and historical evidence are labeled so
> implementation status is not confused with design aspiration.

### Scene 3 — install boundary

Visual command:

```bash
./install.sh --profile solo-operator --dry-run
```

Possible narration:

> Installation is explicit. The dry run shows the profile, package manifests,
> standard directories, and repository link before pacman changes anything.

Do not run the real install on camera unless the demo machine is disposable.

### Scene 4 — dotfile deployment

Visual commands:

```bash
./scripts/apply-dotfiles.sh --dry-run
ls dotfiles
```

Possible narration:

> Dotfiles are deployed separately with GNU Stow. That keeps host package
> installation and user configuration as two reviewable operations.

### Scene 5 — desktop and terminal

Visual:

- clean desktop with NightForge theme;
- terminal startup modules in a demo environment;
- no live VPN, target, engagement, or hostname data.

Possible narration:

> The desktop layer is Omarchy on Hyprland with a small operator override
> layer. The terminal surfaces context quickly, but the public demo uses a
> scrubbed environment.

### Scene 6 — engagement workspace

Visual commands:

```bash
./scripts/engagement/init-engagement.sh demo-engagement example.com
find ~/engage/demo-engagement -maxdepth 2 -type f -o -type d | sort
./scripts/tmux-engage.sh demo-engagement
```

Possible narration:

> Each engagement gets the same directory contract, so evidence, notes, exploit
> work, and active context have predictable homes.

If `find` output is too noisy, use `tree` if installed or a prepared terminal
capture with only demo paths.

### Scene 7 — container toolchain

Visual commands:

```bash
cd ~/engage/demo-engagement
~/.local/share/nightforge/modules/container/scripts/container.sh list
~/.local/share/nightforge/modules/container/scripts/container.sh run web
```

Inside the container, use safe commands such as:

```bash
pwd
whoami
httpx -version
ffuf -V
exit
```

Possible narration:

> Security tools run in rootless Podman profiles. The container sees the
> selected engagement directory as `/work`; it does not receive the whole home
> directory by default.

Correct the displayed path before recording if `NIGHTFORGE_ROOT` differs.
Use the real checkout path when the documented symlink does not exist.

### Scene 8 — audit loop

Visual commands:

```bash
go build -o /tmp/auditctl ./cmd/auditctl
/tmp/auditctl --list | head
```

For report footage, use a sanitized sample generated in the demo environment.
Never show a real workstation audit report unreviewed.

Possible narration:

> The audit is read-only and non-root. It writes owner-only evidence, never
> matched secret values, and leaves root-only inspection as explicit operator
> commands.

### Scene 9 — wider-system boundary

Visual:

- `docs/assets/workstation-context.svg` or the architecture guide section.

Possible narration:

> NightForge is the workstation substrate around wider projects, but those
> projects remain separate. The documentation distinguishes real interfaces
> from planned handoffs.

## B-roll and fallback captures

Capture these as short inserts in case live terminal footage is noisy:

- `docs/README.md` canonical documentation map;
- `docs/adr/README.md` decision index;
- `ROADMAP.md` Now/Next/Later sections;
- `./modules/container/scripts/container.sh list` output;
- sanitized `tree`/`find` output for `demo-engagement`;
- `auditctl --list` output with no sensitive paths beyond repository examples.

## Post-production review

Before publishing, watch the final edit at full screen and check every frame
for:

- usernames, hostnames, and shell prompts;
- internal or real network addresses;
- API keys, tokens, cookies, and command-line secrets;
- client or employer identifiers;
- real engagement names, target names, and notes content;
- browser tab titles, bookmarks, history, downloads, and notifications;
- exact operator-specific key bindings or muscle-memory workflows;
- file paths outside the public repo that reveal operational layout.

If a frame is borderline, blur it or cut it. Do not rely on small font size as
redaction.

## Publishing notes

- Link the video to the repository README and documentation index.
- Keep the raw recording and project files outside the public repository.
- Add only a short public summary; do not paste full terminal transcripts with
  local paths into the repo.
