#!/usr/bin/env bash
set -euo pipefail
umask 077

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export NIGHTFORGE_HARNESS_PY_LIB="$REPO_ROOT/scripts/harness"

# Token tracker — aggregates token/cost data across all Hermes agent profiles.
# Run: scripts/harness/token-tracker.sh
# Output: data/tokens/current.json
#
# Reads every ~/.hermes/profiles/<name>/state.db (cr1ms0n, omp, local, ...)
# and merges per-model / per-day / total rollups. Previously only the
# cr1ms0n profile was read, silently dropping omp/local (Bonsai-27B, Qwen3.5)
# sessions from the dashboard.

OUT="${NIGHTFORGE_DATA_DIR:-$HOME/nightforge/data}/tokens/current.json"
mkdir -p -- "$(dirname -- "$OUT")"
chmod 700 "$(dirname -- "$OUT")"
NOW=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
DAYS=30
TMPDIR=$(mktemp -d)
trap 'rm -rf "$TMPDIR"' EXIT

FOUND_DB=0
i=0
for DB in "$HOME"/.hermes/profiles/*/state.db; do
  [ -f "$DB" ] || continue
  FOUND_DB=1
  i=$((i + 1))
  PM="$TMPDIR/pm.$i.json"
  DY="$TMPDIR/dy.$i.json"
  TT="$TMPDIR/tt.$i.json"

  # Per-model/provider rollup (last N days). Prefer session_model_usage for
  # provider attribution; fall back to session totals only when a session has
  # no usage-bearing model rows.
  sqlite3 -json "$DB" "
    WITH usage AS (
      SELECT
        COALESCE(NULLIF(sm.model, ''), NULLIF(s.model, ''), 'unknown') AS model,
        COALESCE(NULLIF(sm.billing_provider, ''), NULLIF(s.billing_provider, ''), '') AS provider,
        sm.session_id AS session_id,
        COALESCE(sm.input_tokens, 0) AS tokens_in,
        COALESCE(sm.output_tokens, 0) AS tokens_out,
        COALESCE(sm.cache_read_tokens, 0) AS cache_read,
        COALESCE(sm.cache_write_tokens, 0) AS cache_write,
        COALESCE(sm.reasoning_tokens, 0) AS reasoning,
        COALESCE(sm.estimated_cost_usd, 0) AS cost_usd,
        COALESCE(sm.api_call_count, 0) AS requests
      FROM session_model_usage sm
      JOIN sessions s ON s.id = sm.session_id
      WHERE s.started_at > unixepoch('now', '-$DAYS days')
        AND (COALESCE(sm.input_tokens, 0) > 0
          OR COALESCE(sm.output_tokens, 0) > 0
          OR COALESCE(sm.estimated_cost_usd, 0) <> 0)

      UNION ALL

      SELECT
        COALESCE(NULLIF(s.model, ''), 'unknown') AS model,
        COALESCE(NULLIF(s.billing_provider, ''), '') AS provider,
        s.id AS session_id,
        COALESCE(s.input_tokens, 0) AS tokens_in,
        COALESCE(s.output_tokens, 0) AS tokens_out,
        COALESCE(s.cache_read_tokens, 0) AS cache_read,
        COALESCE(s.cache_write_tokens, 0) AS cache_write,
        COALESCE(s.reasoning_tokens, 0) AS reasoning,
        COALESCE(s.estimated_cost_usd, 0) AS cost_usd,
        COALESCE(s.api_call_count, 0) AS requests
      FROM sessions s
      WHERE s.started_at > unixepoch('now', '-$DAYS days')
        AND (COALESCE(s.input_tokens, 0) > 0
          OR COALESCE(s.output_tokens, 0) > 0
          OR COALESCE(s.estimated_cost_usd, 0) <> 0)
        AND NOT EXISTS (
          SELECT 1
          FROM session_model_usage sm
          WHERE sm.session_id = s.id
            AND (COALESCE(sm.input_tokens, 0) > 0
              OR COALESCE(sm.output_tokens, 0) > 0
              OR COALESCE(sm.estimated_cost_usd, 0) <> 0)
        )
    )
    SELECT
      model,
      provider,
      SUM(tokens_in) AS tokens_in,
      SUM(tokens_out) AS tokens_out,
      SUM(cache_read) AS cache_read,
      SUM(cache_write) AS cache_write,
      SUM(reasoning) AS reasoning,
      SUM(cost_usd) AS cost_usd,
      SUM(requests) AS requests,
      COUNT(DISTINCT session_id) AS sessions
    FROM usage
    GROUP BY model, provider
    ORDER BY tokens_in DESC;
  " > "$PM"

  # Daily rollup from session totals so daily and overall totals cannot
  # double-count sessions that have multiple model/provider rows.
  sqlite3 -json "$DB" "
    SELECT
      date(s.started_at, 'unixepoch') AS date,
      COALESCE(SUM(COALESCE(s.input_tokens, 0)), 0) AS tokens_in,
      COALESCE(SUM(COALESCE(s.output_tokens, 0)), 0) AS tokens_out,
      COALESCE(SUM(COALESCE(s.estimated_cost_usd, 0)), 0) AS cost_usd,
      COUNT(*) AS sessions
    FROM sessions s
    WHERE s.started_at > unixepoch('now', '-$DAYS days')
      AND (COALESCE(s.input_tokens, 0) > 0
        OR COALESCE(s.output_tokens, 0) > 0
        OR COALESCE(s.estimated_cost_usd, 0) <> 0)
    GROUP BY date(s.started_at, 'unixepoch')
    ORDER BY date DESC;
  " > "$DY"

  # Totals from session totals for the same reason as the daily rollup.
  sqlite3 -json "$DB" "
    SELECT
      COALESCE(SUM(COALESCE(s.input_tokens, 0)), 0) AS total_tokens_in,
      COALESCE(SUM(COALESCE(s.output_tokens, 0)), 0) AS total_tokens_out,
      COALESCE(SUM(COALESCE(s.estimated_cost_usd, 0)), 0) AS total_cost_usd,
      COUNT(*) AS total_sessions
    FROM sessions s
    WHERE s.started_at > unixepoch('now', '-$DAYS days')
      AND (COALESCE(s.input_tokens, 0) > 0
        OR COALESCE(s.output_tokens, 0) > 0
        OR COALESCE(s.estimated_cost_usd, 0) <> 0);
  " > "$TT"

  for f in "$PM" "$DY" "$TT"; do
    [ -s "$f" ] || printf '[]\n' > "$f"
  done
done

if [ "$FOUND_DB" -eq 0 ]; then
  echo "No Hermes profile state.db found under ~/.hermes/profiles/" >&2
  exit 1
fi

# Merge profile rollups with the repo's Go helper; no Python or jq dependency.
go -C "$REPO_ROOT" run ./cmd/token-rollup \
  -tmpdir "$TMPDIR" \
  -out "$OUT" \
  -last-updated "$NOW" \
  -period-days "$DAYS"

printf 'Written token rollup to %s\n' "$OUT"
