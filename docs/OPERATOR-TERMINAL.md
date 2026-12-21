# Operator Terminal Framework

The operator-terminal framework exists as a stow package in
`dotfiles/operator-terminal/`, but it is **not deployed** on the audited
workstation: `~/.config/operator-terminal` is absent.

## Current package contents

The package contains `operator-init.sh`, `tmux-session-picker.sh`, and 15
module files:

- `container-health.sh`
- `container-status.sh`
- `custom-banner.sh`
- `disk-warning.sh`
- `engagement-context.sh`
- `git-context.sh`
- `lab-status.sh`
- `mitre-logger.sh`
- `network-context.sh`
- `network-speed.sh`
- `obsidian-status.sh`
- `target-tracking.sh`
- `tmux-sessions.sh`
- `vpn-status.sh`
- `workspace-mode.sh`

`operator-init.sh` loads every executable module in
`~/.config/operator-terminal/modules/*.sh`, prints a randomized operator
banner, optionally shows a short `cmatrix` splash, and runs compact
`fastfetch` when available.

## Deployment status

`./scripts/apply-dotfiles.sh` includes the `operator-terminal` package, but
the audited live home directory does not currently have it deployed. The audited
host also uses `/usr/bin/bash` as the login shell and does not have `zsh`
installed, so zsh-oriented operator-terminal behavior is not active even though
zsh dotfile symlinks exist. Verify before assuming module behavior is active:

```bash
ls -la ~/.config/operator-terminal
```

## Engagement workflow

Current `main` includes the engagement initializer and tmux launchers:

```bash
./scripts/engagement/init-engagement.sh acme-corp 192.0.2.0/24
./scripts/tmux-engage.sh acme-corp
```

The zsh aliases also provide `new-engagement` and `ts` wrappers when the zsh
package is deployed and zsh is actually used. On the audited host, use the
scripts directly.

## MITRE logging reality

`dotfiles/operator-terminal/.config/operator-terminal/modules/mitre-logger.sh`
only displays the count and last technique from a `mitre.log` file when the
current directory is under `~/engage`. It does not provide a `mitre log`
command. The zsh `mitre` alias is a viewer for `mitre.log`, not a logging
interface.

## Engagement context

`engagement-context.sh` displays context when `$PWD` is under `~/engage` and
optionally reads `.engagement` metadata. Current engagement creation writes
`.engagement`, `.target`, `mitre.log`, and a notes template. Treat the display
module and the workflow scripts as related but still thin integration rather
than a mature operator terminal platform.

## Performance note

The old documentation quoted a sub-100 ms startup measurement. That was a
point-in-time measurement from a prior machine/configuration and is not
verified current-state evidence. Measure again after deployment before making
performance claims.
