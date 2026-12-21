# Container module

Experimental rootless Podman profiles managed by `cmd/containerctl`.

Canonical user documentation: [`docs/CONTAINER.md`](../../docs/CONTAINER.md).
Quick commands: [`docs/CONTAINER-QUICKREF.md`](../../docs/CONTAINER-QUICKREF.md).

Current truth:

- Profiles: `toolbox`, `ad`, `re`, `web`
- Command surface: `build`, `build-all`, `run`, `export`, `import`, `list`, `clean`
- Runtime mount: one selected directory at `/work`
- Automatic five-root mounts: not implemented
- Audited host: rootless Podman works, but no `offsec-*` images are currently built

Do not treat this module as finished engagement infrastructure until Beads
issue `nightforge-4rh` is resolved.
