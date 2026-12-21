# OSINT & Reconnaissance Workflow

Use these scripts only for authorized targets and within written scope.

## Available pipelines

Two recon scripts exist:

- `scripts/recon/recon-pipeline-v2.sh`
- `scripts/recon/recon-pipeline-v3.sh`

Both implement four phases, not the seven stages described by older docs:

1. Asset discovery
2. Service discovery
3. Deep enumeration
4. Reporting

## v2 summary

`recon-pipeline-v2.sh` uses tools including amass, naabu, httpx, dnsx, ffuf,
webanalyze, gitleaks, and cloud_enum. It supports:

```bash
./scripts/recon/recon-pipeline-v2.sh -m fast target.example
./scripts/recon/recon-pipeline-v2.sh -m balanced --scope inscope.txt --exclude outofscope.txt target.example
./scripts/recon/recon-pipeline-v2.sh -m deep --no-cloud --no-secrets target.example
```

Modes are `fast`, `balanced`, and `deep`. Scope/exclusion files and custom
port lists are supported.

## v3 summary

`recon-pipeline-v3.sh` shifts the subdomain/tooling chain toward subfinder,
alterx, puredns, naabu, httpx, dnsx, nuclei, ffuf, gitleaks, and cloud_enum.
It adds:

- `--shield-mode` passive-safe operation
- `--ip <address>` direct-IP targeting
- custom `--resolvers` and `--wordlist` paths
- `REPORT.json` output in shield mode

Example:

```bash
./scripts/recon/recon-pipeline-v3.sh --shield-mode --ip 192.0.2.10 target.example
```

## Important caveats

- The required recon binaries are not necessarily installed on the host.
  Inspect the script and verify each dependency before use.
- There is no `scripts/recon/README.md`.
- There is no `scripts/zellij/zellij-launch.sh`.
- The experimental web container copies v2 as `recon-pipeline`; no `offsec-*`
  images are currently built on the audited host, so verify or build the image
  before relying on that path.
- Default v3 wordlist/resolver paths point under `~/Tools/wordlists/SecLists`;
  verify they exist or pass explicit paths.

## API keys

OSINT API key setup is documented in [API-SETUP.md](API-SETUP.md). Keep keys
out of git and mount/read them only as needed.
