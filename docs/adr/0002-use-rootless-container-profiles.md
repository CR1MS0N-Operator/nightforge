# ADR 0002: Use rootless Podman profiles with explicit runtime mounts

- Status: Accepted
- Date: 2026-02-13
- Implementation evidence: [cmd/containerctl](../../cmd/containerctl/), [modules/container](../../modules/container/), [docs/CONTAINER.md](../CONTAINER.md)

## Context

Offensive-security work pulls in large, fast-moving toolchains. Installing
every tool directly on the host makes the workstation harder to reproduce,
increases dependency conflict risk, and blurs the boundary between host
configuration and engagement tooling.

NightForge needs reproducible, minimal, locally controlled tool environments
that can be moved to an offline target after the initial build.

## Decision

Use rootless Podman container profiles managed by `containerctl`:

- `toolbox` is the shared Arch Linux base;
- `web`, `re`, and `ad` derive from `toolbox` with focused tooling;
- builds use host networking and create semantic-version plus date tags;
- images can be exported as Docker-archive tar files and imported on offline
  targets;
- runtime uses bridge networking, the image's non-root `operator` user, and
  only the caller-selected `WORK_DIR` mounted at `/work:z`;
- `container.sh` is only a compatibility wrapper around the Go CLI.

The broader five-root workstation directory contract is **not** automatically
mounted. `--userns=keep-id` is not currently passed. Those are explicit known
gaps, not hidden behavior.

## Consequences

Positive:

- host installation stays smaller and more reproducible;
- each profile has a bounded purpose instead of a kitchen-sink image;
- export/import supports offline or air-gapped transfer after an initial build;
- the Go CLI gives the workflow deterministic error handling and testable
  command behavior.

Negative / cost:

- initial builds depend on live upstream package repositories, Python package
  indexes, Go module sources, and GitHub;
- the single `/work` mount is less ergonomic than automatically exposing all
  engagement roots;
- file-ownership behavior can be awkward without a user-namespace decision;
- `NET_RAW` and `NET_ADMIN` remain security-relevant runtime capabilities.

## Evidence and notes

- Runtime command construction is in `cmd/containerctl/main.go`.
- Profile Containerfiles are under `modules/container/*/Containerfile`.
- Package manifests are under `manifests/`.
- The current user-facing behavior is documented in
  [docs/CONTAINER.md](../CONTAINER.md) and
  [docs/CONTAINER-QUICKREF.md](../CONTAINER-QUICKREF.md).
