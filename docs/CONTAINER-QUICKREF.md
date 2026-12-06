# Container Quick Reference

Experimental rootless Podman profiles. Verify images and mount behavior before
operational use.

## Build

```bash
# Build toolbox only
./modules/container/scripts/container.sh build toolbox

# Build toolbox then ad/re/web
./modules/container/scripts/container.sh build-all

# Rebuild one profile
./modules/container/scripts/container.sh build web
```

## Run

```bash
# Mount the current directory at /work
./modules/container/scripts/container.sh run web

# Mount an explicit work directory
WORK_DIR=~/engage/example ./modules/container/scripts/container.sh run web
```

Only one directory is mounted at `/work`. The runtime does not automatically
mount all five operator roots.

## Inspect and maintain

```bash
./modules/container/scripts/container.sh list
./modules/container/scripts/container.sh clean
```

## Export/import

```bash
./modules/container/scripts/container.sh export web
./modules/container/scripts/container.sh import offsec-web-0.1.0-YYYYMMDD.tar
```

Exports are written to `EXPORT_DIR` if set, otherwise the caller's current
directory.

## Troubleshooting

| Symptom | Check |
|---------|-------|
| Image missing | `./modules/container/scripts/container.sh list`; build the profile first |
| Base image missing | build `toolbox` before derived profiles |
| Go unavailable on target | prebuild `bin/containerctl` or set `NIGHTFORGE_CONTAINERCTL` |
| Permission problems in `/work` | do not default to `chmod 777`; the mount/user-namespace design is part of `nightforge-4rh` |
| Network expectations unclear | bridge networking provides outbound NAT; do not treat it as offline isolation |
