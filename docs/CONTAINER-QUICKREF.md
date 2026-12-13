# Container Build & Run Quick Reference

## Initial Setup

1. **Build toolbox first** (base layer for all profiles):
   ```bash
   ./modules/container/scripts/container.sh build toolbox
   ```

2. **Build all profiles** (recommended):
   ```bash
   ./modules/container/scripts/container.sh build-all
   ```

## Running Containers

Each run mounts `WORK_DIR` (default: your current directory) at `/work`.
For engagement work, `cd ~/engage/<name>` first so that directory becomes the
container workspace. The five standard roots are not mounted automatically.

```bash
# Run AD engagement container
./modules/container/scripts/container.sh run ad

# Run reverse engineering container
./modules/container/scripts/container.sh run re

# Run web recon container
./modules/container/scripts/container.sh run web
```

## Rebuilding After Changes

```bash
# Rebuild single profile (e.g., after updating ad-packages.txt)
./modules/container/scripts/container.sh build ad

# Rebuild all profiles (after toolbox changes)
./modules/container/scripts/container.sh build-all
```

## Maintenance

```bash
# List all built images
./modules/container/scripts/container.sh list

# Clean up dangling images
./modules/container/scripts/container.sh clean

# Export for air-gapped engagement
./modules/container/scripts/container.sh export ad
# Produces: offsec-ad-0.1.0-20260214.tar

# Import on target system
./modules/container/scripts/container.sh import offsec-ad-0.1.0-20260214.tar
```

## Version Tagging

Each build creates two tags:
- **Version tag**: `localhost/offsec-ad:0.1.0` (stable reference)
- **Date tag**: `localhost/offsec-ad:20260214` (point-in-time snapshot)

To update the version, edit the `version` constant in `cmd/containerctl/main.go`

## Troubleshooting

### Build fails with "cannot perform this operation unless you are root"
- Ensure Containerfile has `USER root` before `RUN pacman` commands
- Check that toolbox builds successfully first

### Container can't find base image
- Derived profiles build `FROM ${TOOLBOX_IMAGE}`, which `containerctl` sets to
  `localhost/offsec-toolbox:<VERSION>`; the Containerfile default is `0.1.0`
  for standalone builds
- Rebuild toolbox if needed: `./modules/container/scripts/container.sh build toolbox`

### Python packages fail to install
- Check that `python` and `python-pip` are in the profile's packages.txt
- Keep `pip install --break-system-packages --require-hashes` in the
  Containerfile and regenerate the matching `requirements.in` /
  `requirements.txt` pair rather than loosening hash verification

## Architecture

```
toolbox (base)
├── ad-profile    (Impacket, Kerberos, LDAP)
├── re-profile    (radare2, GDB, pwntools)
└── web-profile   (nmap, naabu, httpx, ffuf)
```

All profiles inherit from toolbox and add specialized tooling.
