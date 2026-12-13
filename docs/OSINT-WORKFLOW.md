# OSINT & Reconnaissance Workflow

**Version**: current tree
**Updated**: December 2026

## Philosophy

**CLI-first for repeatability and scriptability.** Use web UIs only for:
- Initial exploration of a new data source
- Visual correlation (graphs, maps, timelines)
- Tools without good CLI alternatives

---

## Quick Start

```bash
# From an engagement workspace, launch the web profile. NIGHTFORGE_ROOT is
# the checkout symlink created by install.sh (default ~/.local/share/nightforge).
cd ~/engage/<engagement-name>
~/.local/share/nightforge/modules/container/scripts/container.sh run web

# Inside the container, run the installed v2 pipeline
recon-pipeline example.com
```

The web image installs `scripts/recon/recon-pipeline-v2.sh` as
`recon-pipeline`. It implements the TBHM-style v2.1 pipeline with fast,
balanced, and deep modes, scope/exclusion files, port selection, and optional
cloud/content/secret stages. Cloud asset discovery is intentionally **off by
default** in both v2 and v3 because keyword matching can identify assets
outside strict host scope; pass `--cloud` only when the engagement rules
explicitly authorize that broader discovery.

Scope filtering is fail-closed and filters both hostnames and resolved DNS
addresses. It is still a point-in-time control: downstream scanners resolve
hostnames again, so a hostile or changing DNS answer can theoretically differ
from the address that was validated. Use direct in-scope IPs (`--ip` in v3)
when that distinction matters. Nuclei templates are operator-managed input;
keep `NUCLEI_TEMPLATES_DIR` pinned/audited in the environment rather than
letting a scanner auto-update arbitrary templates.

`scripts/recon/recon-pipeline-v3.sh` exists in the repository as the newer
Euphrates-oriented variant. It adds `--shield-mode`, `--ip`, custom resolver
and wordlist flags, nuclei output, and `REPORT.json` in shield mode. Run it
explicitly from the repo when those tools and wordlists are available; it is
not the script currently installed as `recon-pipeline` in the web image.

## Related Documentation

- [API Setup Guide](API-SETUP.md) — configure Shodan, Censys, VirusTotal, etc.
- [Container Guide](CONTAINER.md) — container build/run/export workflow
- Recon scripts: [`scripts/recon/`](../scripts/recon/)
