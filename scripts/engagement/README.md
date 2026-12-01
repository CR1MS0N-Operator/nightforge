# Engagement Directory Management

Scripts for creating and managing penetration testing engagement directories.

## create-engagement.sh

Creates the standard NightForge directory contract for one engagement:

```text
~/engage/<name>/       working files, recon output, reports
~/loot/<name>/         sensitive artifacts (0700)
~/notes/<name>/        notes
~/exploitdev/<name>/   exploit development
```

Compatibility symlinks inside `~/engage/<name>/` point `loot/`, `notes/`, and
`exploitdev/` at the standard roots so the shell aliases continue to work.

### Usage

```bash
./scripts/engagement/create-engagement.sh <engagement-name> [target]
./scripts/engagement/create-engagement.sh <engagement-name> [target] --force
```

### Example

```bash
./scripts/engagement/create-engagement.sh acme-corp-2026 192.0.2.0/24
```

The script writes `.engagement`, `.target`, `mitre.log`, and a notes template.
It is idempotent: existing metadata and notes are kept unless `--force` is used.

## init-engagement.sh

`new-engagement` is the user-facing alias for `init-engagement.sh` after dotfiles
are installed. It creates the engagement and points `~/engage/current` at it:

```bash
new-engagement acme-corp-2026 192.0.2.0/24
```

## tmux workspace

After creating the engagement, launch its tmux layout:

```bash
./scripts/tmux-engage.sh acme-corp-2026
```

For the base operator session instead, use:

```bash
./scripts/tmux-layout.sh
```

## Directory roots

Override the standard roots with environment variables when needed:

- `NIGHTFORGE_ENGAGE_ROOT` (default `~/engage`)
- `NIGHTFORGE_LOOT_ROOT` (default `~/loot`)
- `NIGHTFORGE_NOTES_ROOT` (default `~/notes`)
- `NIGHTFORGE_EXPLOITDEV_ROOT` (default `~/exploitdev`)
