# Cleanup Candidates

Consolidated audit of stale or deferred structure issues. This file was
reviewed on 2026-12-13 during the documentation-suite pass. Entries marked
resolved are kept only as historical notes; unresolved entries are the actual
remaining candidates.

## Remaining candidates

| # | Path / issue | Evidence | Status | Recommended action |
|---|--------------|----------|--------|--------------------|
| 7 | `modules/nightowl/` | Contains only `scripts/nightowl-layout.sh` and an empty `docs/NIGHTOWL_INTEGRATION.md`; `scripts/setup/directory-migration.sh` deletes `~/engage/nightowl` | Legacy optional integration, apparently inactive | Operator decision: document it as a supported legacy integration or remove the module in a dedicated cleanup PR |
| 12 | GitNexus index missing for nightforge | `AGENTS.md` says the repo is not currently indexed and points to `npx gitnexus analyze` | Unverified in this documentation pass | Run indexing only if the operator still uses GitNexus; otherwise remove or update the AGENTS.md note |

## Resolved since the original audit

| # | Path / issue | Current evidence |
|---|--------------|------------------|
| 1 | `10-Stack/architecture/` | Not present in the current checkout |
| 2 | `internal/cache/` | Not present in the current checkout |
| 3 | `data/stream_store/` | Not present in the current checkout |
| 4 | `data/state_store.db/` | Not present in the current checkout or tracked tree |
| 5 | `80-Operations/infra/langfuse/` | Not present in the current checkout |
| 6 | `80-Operations/scripts/memory/` | Not present in the current checkout |
| 8 | Legacy unserved `internal/server` and `internal/handler` implementations | Removed in the 2026-12 dead-code sweep |
| 9 | Go module path consistency | `go.mod` and origin both use `CR1MS0N-Operator/nightforge` |
| 11 | Missing license file | [LICENSE](../LICENSE) exists and contains the MIT license text |

## Rules

- Do not delete anything in `data/` without explicit operator sign-off.
- Do not remove legacy modules or tracked content during documentation-only
  passes.
- When a cleanup item is resolved, update or remove its row in the same PR.
- Keep this file short; once the remaining candidates are resolved, consider
  retiring it to `docs/archive/` rather than keeping a permanent stale-audit
  document.
