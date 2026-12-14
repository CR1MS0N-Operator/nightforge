# Container Profile Architecture

## Overview

Rootless Podman container profiles for offensive security workflows. Each profile is:
- **Reproducible**: Built from version-controlled manifests
- **Minimal**: Only includes necessary tools for its purpose
- **Modular**: Profiles are independent and composable
- **Local-first after build**: images can be exported/imported for offline use

## Profile Structure

```
toolbox (base)
├── ad    → Active Directory engagement tooling
├── re    → Reverse engineering & vuln research
└── web   → Web recon & enumeration
```

### toolbox (base layer)
- Minimal Arch Linux with core CLI utilities
- Python runtime shared by the derived profiles
- Network utilities, git, tmux, neovim, ripgrep/fd/fzf/bat/zoxide/yazi/jq
- Inspect local image sizes with `./modules/container/scripts/container.sh list`;
  sizes change with Arch package updates

### ad
- **Purpose**: Enterprise AD engagements, Kerberos abuse, LDAP interrogation
- **Key tools**: Impacket, Kerberos (krb5), Samba, LDAP utilities, DNS utilities
- **Use case**: Domain enumeration, credential attacks, lateral-movement preparation

### re
- **Purpose**: Binary analysis, vulnerability research, exploit development
- **Key tools**: radare2, GDB, binutils, strace/ltrace, pwntools, ROPgadget,
  capstone, unicorn, one_gadget
- **Use case**: Reverse engineering, ROP-chain building, binary exploitation

### web
- **Purpose**: Web reconnaissance, service enumeration, HTTP tooling
- **Key tools**: nmap, rustscan, amass, naabu, httpx, dnsx, ffuf, webanalyze,
  gitleaks, cloud_enum, requests
- **Use case**: External attack-surface mapping, web application discovery,
  and scoped recon pipelines

## Directory Contract

The current CLI mounts exactly one host directory: `WORK_DIR` (default: the
caller's current directory) at `/work:Z`. Run from `~/engage/<name>` when the
engagement directory should be the container workspace. The broader
`engage/loot/notes/exploitdev/projects` contract is not mounted automatically.

## Build System

### Quick Start
```bash
# Build all profiles
./modules/container/scripts/container.sh build-all

# Build individual profile
./modules/container/scripts/container.sh build ad

# Run profile
./modules/container/scripts/container.sh run ad
```

### Version Management
Each build creates two tags:
- `localhost/offsec-ad:0.1.0` - Stable version reference
- `localhost/offsec-ad:20260214` - Date-stamped snapshot

Update the `version` constant in `cmd/containerctl/main.go` to bump versions.

### Air-Gapped Workflows
```bash
# Export for offline use
./modules/container/scripts/container.sh export ad
# Produces: offsec-ad-0.1.0-20260214.tar

# Import on target
./modules/container/scripts/container.sh import offsec-ad-0.1.0-20260214.tar
```

The commands are implemented in Go (`cmd/containerctl`); `container.sh` is a
thin wrapper. With a working Go toolchain the wrapper builds the CLI and runs
the binary directly, so container exit codes pass through unchanged. On an
air-gapped target without Go — or where `go build` fails — the wrapper falls
back to a prebuilt binary; build one beforehand and copy it with the repo:

```bash
go build -o bin/containerctl ./cmd/containerctl
# on the target: the wrapper uses bin/containerctl, or set
# NIGHTFORGE_CONTAINERCTL=/path/to/containerctl
```

## Design Principles

### No Kitchen Sink
Each profile contains only tools relevant to its purpose. Avoid tool hoarding.

### Explicit Mounts Only
Never mount `$HOME` or `/`. Containers see only declared directories.

### Rootless by Default
All profiles run as the image's non-root `operator` user through rootless Podman with `--userns=keep-id`. Runtime containers use bridge networking, `no-new-privileges`, drop all capabilities, and add back only `NET_RAW`; `NET_ADMIN` and host networking are intentionally not granted.

### Package provenance
Prefer official Arch repos where practical. The Arch base image is pinned by digest, Python dependencies are exact-pinned and hash-locked in per-profile `requirements.txt` files, Go-built tools are exact-pinned in `modules/container/web/go-tools.txt` with explicit dependency-vulnerability overrides, cloud_enum is pinned by commit, Ruby gems are exact-pinned and SHA-256 verified before installation, and every build starts with a full `pacman -Syu` system upgrade. Pacman itself is a rolling signed package source, so rebuilding images is the supported way to pick up Arch security updates. Initial builds are network-dependent.

## Package Manifest Format

Manifests in `manifests/*.txt`:
- Comments start with `#` on their own line
- No inline comments (breaks grep filtering)
- One package per line
- Blank lines ignored

Example:
```
# Kerberos tooling
krb5

# LDAP utilities
openldap
```

## Known Issues & Workarounds

### Pacman file ownership
Do not use broad `pacman --overwrite` flags in these images. Package file
conflicts should fail the build so they can be resolved deliberately; silent
overwrite masks ownership/integrity errors. Full-system upgrades currently
build without that workaround.

### Python 3.14 Compatibility
Some packages (e.g., `ropper`) have deprecated `ast.Str` usage. Use maintained alternatives:
- ROPgadget (instead of ropper)
- Modern Impacket builds

### Non-repository tool provenance
The `web` profile does not rely only on Arch packages: it installs Python
packages, Go-built tools, an AUR helper during the build, and GitHub sources.
Treat initial builds as network-dependent supply-chain operations. Review the
Containerfile before building and use export/import for offline transfer after
a trusted build exists.

`amass`, `naabu`, `httpx`, `dnsx`, `ffuf`, `webanalyze`, and `gitleaks` are
not installed from the AUR or with `@latest`. `install-go-tools.sh` resolves
exact module versions from `modules/container/web/go-tools.txt`, downloads the
complete module graph, builds with `-trimpath -buildvcs=false`, and removes
the Go compiler/base-devel tooling from the final web image.

## See Also
- [CONTAINER-QUICKREF.md](CONTAINER-QUICKREF.md) - Command reference
- [ROADMAP.md](../ROADMAP.md) - Forward-looking repository roadmap
- [DECISIONS.md](DECISIONS.md) - Architectural choices
