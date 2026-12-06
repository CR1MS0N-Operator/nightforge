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

`init-engagement.sh` creates the engagement and points `~/engage/current` at it:

```bash
./scripts/engagement/init-engagement.sh acme-corp-2026 192.0.2.0/24
```

If an older migration left `~/engage/current` as a real directory, the initializer moves it intact to `~/engage/.archive/current-<timestamp>-<pid>` before creating the active-engagement symlink. A regular file named `current` still fails closed.

If your interactive shell sources the zsh aliases, `new-engagement` is a convenience
function for the same initializer.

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

`current`, `base`, and `ops` are reserved engagement names: `current` is the active-engagement pointer, while `base` and `ops` are tmux launcher shortcuts. Relative root overrides are resolved to absolute paths before directories and links are created.

Override the standard roots with environment variables when needed:

- `NIGHTFORGE_ENGAGE_ROOT` (default `~/engage`)
- `NIGHTFORGE_LOOT_ROOT` (default `~/loot`)
- `NIGHTFORGE_NOTES_ROOT` (default `~/notes`)
- `NIGHTFORGE_EXPLOITDEV_ROOT` (default `~/exploitdev`)

## Live-state note

These scripts are implemented in the repository, but they do not imply the
audited host has already initialized the operator directories. Check
`~/engage`, `~/loot`, `~/notes`, and `~/exploitdev` before assuming an active
engagement exists.
