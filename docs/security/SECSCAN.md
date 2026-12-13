# Deterministic Security Scanning

NightForge uses the estate's `secscan` CLI: a deterministic Go scanner with a
fixed rule set, stable fingerprints, and no network, clock, or randomness in
the scan itself. The same checkout scanned with the same scanner commit
produces the same report, so a person, CI job, or any agent/model can triage
the same result.

## CI wiring

`.github/workflows/security-scan.yml` calls the reusable workflow in
`CR1MS0N-Operator/.github`. Both the reusable workflow reference and the
`secscan-ref` input are pinned to commit
`4fe9190401cc6a0436edbf6c73691b31aa2a7bfb`.

The local configuration is `.security/secscan.json`:

```json
{
  "fail_on": "medium",
  "scan_docs": false,
  "scan_tests": false
}
```

`scan_docs` and `scan_tests` stay off because insecure examples in prose or
fixtures are not necessarily shipped behavior. Secret rules still scan those
files because a real secret in documentation or a test is still leaked. There
is intentionally no `.security/secscan-baseline.json`: no accepted security
risks are currently recorded.

## Run locally

Build the scanner from the pinned estate commit rather than a moving branch:

```bash
scanner_src=$(mktemp -d)
scanner_bin=$(mktemp -d)
git clone https://github.com/CR1MS0N-Operator/.github "$scanner_src"
git -C "$scanner_src" checkout 4fe9190401cc6a0436edbf6c73691b31aa2a7bfb
(cd "$scanner_src/secscan" && GOWORK=off go build -trimpath -o "$scanner_bin/secscan" ./cmd/secscan)
"$scanner_bin/secscan" scan .
```

Useful variants:

```bash
"$scanner_bin/secscan" scan -format json -out secscan-report.json .
"$scanner_bin/secscan" scan -format sarif -out secscan-report.sarif .
"$scanner_bin/secscan" rules
```

Do not commit generated reports: they are evidence artifacts, not source.

## Triage rules

1. Reproduce or inspect the matched code before deciding.
2. Fix real findings at their root cause; do not suppress them because the
   project is operator-facing or because only one installation is expected.
3. Suppress only false positives or non-security fixtures, inline and with a
   reason that a reviewer can audit:

   ```go
   // secscan:ignore SEC-SECRET-PRIVATE-KEY -- generated test fixture, not a real key
   ```

4. Keep the reason beside the matched line or on the line immediately above
   it; bare `secscan:ignore` comments are invalid.
5. A baseline entry is an accepted risk and must not be added while
   `SECURITY.md` records that there are no accepted security risks.

The scanner's rule catalog, output formats, and agent skill live in the
central `CR1MS0N-Operator/.github` repository under
`docs/security-scanning.md` and `skills/secscan/`.
