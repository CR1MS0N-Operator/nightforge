# Container Profiles

Rootless Podman profiles for offensive-security workflows. The container
system is **active-but-experimental**: the command surface exists in
`cmd/containerctl`, but the images are not yet verified as reproducible
engagement infrastructure.

## Current status

| Fact | Current state |
|------|---------------|
| CLI | `cmd/containerctl` |
| Wrapper | `modules/container/scripts/container.sh` |
| Profiles | `toolbox`, `ad`, `re`, `web` |
| Version tag | `localhost/offsec-<profile>:0.1.0` plus a date tag |
| Audited host images | no `offsec-*` images present |
| Runtime mount | one selected work directory at `/work` |
| Automatic five-root mounts | not implemented |
| `--userns=keep-id` | not currently used |

Hardening and reproducibility work is tracked in Beads issue `nightforge-4rh`.
Do not treat these containers as finished engagement infrastructure until that
issue is resolved and images are built/tested on the host.

## Profile shape

```text
toolbox (base)
├── ad   → Active Directory / enterprise engagement tooling
├── re   → reverse engineering and exploit development
└── web  → web reconnaissance and enumeration
```

### toolbox

Minimal Arch base with core CLI tooling, tmux, Neovim, Python, and Python pip.
Package input: `modules/container/toolbox/packages.txt`.

### ad

Adds Kerberos, LDAP, SMB tooling from `manifests/ad-packages.txt` and installs
`impacket` with pip.

### re

Adds radare2, GDB, binutils, tracing/debugging and build packages from
`manifests/re-packages.txt`, plus pip-installed `pwntools`, `ROPgadget`,
`capstone`, `unicorn`, and gem-installed `one_gadget`.

### web

Adds network/HTTP/DNS packages from `manifests/web-packages.txt`, pip-installed
`requests`, Go-installed `amass`, `naabu`, `httpx`, `dnsx`, `ffuf`,
`webanalyze`, and `gitleaks`, plus a GitHub checkout of `cloud_enum`. It copies
`scripts/recon/recon-pipeline-v2.sh` into the image as `recon-pipeline`.

The Go-installed tools currently use floating refs such as `@latest` or
`@master`; this is a reproducibility gap, not a finished version policy.

## Commands

```bash
# Build all profiles; toolbox is built first
./modules/container/scripts/container.sh build-all

# Build one profile
./modules/container/scripts/container.sh build web

# Run one profile
./modules/container/scripts/container.sh run web

# List built offsec-* images
./modules/container/scripts/container.sh list

# Export/import for transfer
./modules/container/scripts/container.sh export web
./modules/container/scripts/container.sh import offsec-web-0.1.0-YYYYMMDD.tar

# Remove dangling images
./modules/container/scripts/container.sh clean
```

`container.sh` is a thin wrapper. With a working Go toolchain it builds a
development binary and execs it so container exit codes pass through. For an
offline target, prebuild the CLI with:

```bash
go build -o bin/containerctl ./cmd/containerctl
```

or set `NIGHTFORGE_CONTAINERCTL=/path/to/containerctl`.

## Runtime mount contract

`run` mounts exactly one host directory at `/work`:

1. `WORK_DIR` if set,
2. otherwise the caller's current directory.

Relative `WORK_DIR` and `EXPORT_DIR` values are resolved against the caller's
directory, not the repository root.

The older five-root directory contract (`~/engage`, `~/loot`, `~/notes`,
`~/exploitdev`, `~/projects`) is a host workflow contract only. It is not an
automatic container mount contract in the current implementation.

## Security caveats

The current runtime is a starting point, not a hardened boundary:

- It adds `NET_RAW` and `NET_ADMIN` broadly.
- The bridge network provides outbound NAT; “isolated” does not mean offline
  or strongly contained.
- It does not use `--userns=keep-id`, `no-new-privileges`, a read-only root
  filesystem, seccomp customization, or per-profile capability matrices.
- The “not in an engagement directory” prompt suggests `chmod 777 .`; treat
  that as a design smell to replace, not a recommended practice.
- Rootless Podman reduces host impact but does not make untrusted exploit or
  malware-analysis workflows safe by default.

## Build reproducibility caveats

- Arch base images and `pacman -Syu` are rolling inputs.
- Several web tools install from floating Go refs.
- `cloud_enum` is cloned from GitHub without a pinned commit in the
  Containerfile.
- Image sizes in older docs were point-in-time measurements and are not
  reproduced here as current claims.

## See also

- [Container quick reference](CONTAINER-QUICKREF.md)
- [OSINT workflow](OSINT-WORKFLOW.md)
- Beads issue `nightforge-4rh` — hardening/reproducibility pass
