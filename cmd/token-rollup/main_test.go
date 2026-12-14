package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMergeCombinesProfilesByModelAndProvider(t *testing.T) {
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "pm.1.json"), []perModelInput{
		{Model: "model-x", Provider: "alpha", TokensIn: 100, TokensOut: 40, CacheRead: 5, CacheWrite: 2, Reasoning: 3, CostUSD: 0.1, Requests: 2, Sessions: 1},
		{Model: "model-x", Provider: "beta", TokensIn: 50, TokensOut: 20, CostUSD: 0.2, Requests: 1, Sessions: 1},
		{Model: "model-y", TokensIn: 10, TokensOut: 5, CostUSD: 0.05, Requests: 1, Sessions: 1},
	})
	writeJSON(t, filepath.Join(dir, "pm.2.json"), []perModelInput{
		{Model: "model-x", Provider: "alpha", TokensIn: 25, TokensOut: 10, CacheRead: 1, CostUSD: 0.2, Requests: 3, Sessions: 2},
		{Model: "model-z", Provider: "alpha", TokensIn: 5, TokensOut: 2, CostUSD: 0.01, Requests: 1, Sessions: 1},
	})
	writeJSON(t, filepath.Join(dir, "dy.1.json"), []dailyInput{
		{Date: "2026-12-01", TokensIn: 100, TokensOut: 40, CostUSD: 0.1, Sessions: 1},
		{Date: "2026-11-30", TokensIn: 10, TokensOut: 5, CostUSD: 0.05, Sessions: 1},
	})
	writeJSON(t, filepath.Join(dir, "dy.2.json"), []dailyInput{
		{Date: "2026-12-01", TokensIn: 25, TokensOut: 10, CostUSD: 0.2, Sessions: 2},
	})
	writeJSON(t, filepath.Join(dir, "tt.1.json"), []totalsInput{{TotalTokensIn: 110, TotalTokensOut: 45, TotalCostUSD: 0.15, TotalSessions: 2}})
	writeJSON(t, filepath.Join(dir, "tt.2.json"), []totalsInput{{TotalTokensIn: 25, TotalTokensOut: 10, TotalCostUSD: 0.2, TotalSessions: 2}})

	got, err := merge(dir, "2026-12-01T00:00:00Z", 30)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastUpdated != "2026-12-01T00:00:00Z" || got.PeriodDays != 30 {
		t.Fatalf("metadata = %+v", got)
	}
	if got.Totals.TotalTokensIn != 135 || got.Totals.TotalTokensOut != 55 || got.Totals.TotalSessions != 4 {
		t.Fatalf("totals = %+v", got.Totals)
	}
	if got.Totals.TotalCostUSD != 0.35 {
		t.Fatalf("total cost = %v, want rounded 0.35", got.Totals.TotalCostUSD)
	}
	if len(got.PerModel) != 4 {
		t.Fatalf("per_model len = %d, want 4: %+v", len(got.PerModel), got.PerModel)
	}

	first := got.PerModel[0]
	if first.Model != "model-x" || providerString(first.Provider) != "alpha" {
		t.Fatalf("first row = %+v", first)
	}
	if first.TokensIn != 125 || first.TokensOut != 50 || first.CacheRead != 6 || first.CacheWrite != 2 || first.Reasoning != 3 {
		t.Fatalf("first row sums = %+v", first)
	}
	if first.CostUSD != 0.3 || first.Requests != 5 || first.Sessions != 3 {
		t.Fatalf("first row cost/request/session = %+v", first)
	}

	var beta, unknownProvider *perModelOutput
	for i := range got.PerModel {
		row := &got.PerModel[i]
		if row.Model == "model-x" && providerString(row.Provider) == "beta" {
			beta = row
		}
		if row.Model == "model-y" {
			unknownProvider = row
		}
	}
	if beta == nil || beta.TokensIn != 50 || beta.CostUSD != 0.2 {
		t.Fatalf("beta row = %+v", beta)
	}
	if unknownProvider == nil || unknownProvider.Provider != nil || unknownProvider.TokensIn != 10 {
		t.Fatalf("unknown provider row = %+v", unknownProvider)
	}

	if len(got.Daily) != 2 || got.Daily[0].Date != "2026-12-01" || got.Daily[1].Date != "2026-11-30" {
		t.Fatalf("daily = %+v", got.Daily)
	}
	if got.Daily[0].TokensIn != 125 || got.Daily[0].TokensOut != 50 || got.Daily[0].Sessions != 3 {
		t.Fatalf("daily first = %+v", got.Daily[0])
	}
	if got.Daily[0].CostUSD != 0.3 {
		t.Fatalf("daily cost = %v, want rounded 0.3", got.Daily[0].CostUSD)
	}
}

func TestMergeHandlesBracketedTempDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "[ssd]")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeJSON(t, filepath.Join(dir, "pm.1.json"), []perModelInput{{Model: "model-x", TokensIn: 7, CostUSD: 0.0000004, Requests: 1, Sessions: 1}})
	writeJSON(t, filepath.Join(dir, "dy.1.json"), []dailyInput{{Date: "2026-12-01", TokensIn: 7, CostUSD: 0.0000004, Sessions: 1}})
	writeJSON(t, filepath.Join(dir, "tt.1.json"), []totalsInput{{TotalTokensIn: 7, TotalTokensOut: 3, TotalCostUSD: 0.0000004, TotalSessions: 1}})

	got, err := merge(dir, "2026-12-01T00:00:00Z", 30)
	if err != nil {
		t.Fatal(err)
	}
	if got.Totals.TotalTokensIn != 7 || got.Totals.TotalCostUSD != 0.0000004 {
		t.Fatalf("totals = %+v", got.Totals)
	}
	if len(got.PerModel) != 1 || got.PerModel[0].CostUSD != 0.0000004 {
		t.Fatalf("per_model = %+v", got.PerModel)
	}
}

func TestRunWritesCurrentJSON(t *testing.T) {
	dir := t.TempDir()
	writeJSON(t, filepath.Join(dir, "pm.1.json"), []perModelInput{{Model: "model-x", Provider: "alpha", TokensIn: 7, CostUSD: 0.01, Requests: 1, Sessions: 1}})
	writeJSON(t, filepath.Join(dir, "dy.1.json"), []dailyInput{{Date: "2026-12-01", TokensIn: 7, CostUSD: 0.01, Sessions: 1}})
	writeJSON(t, filepath.Join(dir, "tt.1.json"), []totalsInput{{TotalTokensIn: 7, TotalCostUSD: 0.01, TotalSessions: 1}})
	out := filepath.Join(t.TempDir(), "current.json")

	var stdout, stderr bytes.Buffer
	code := run([]string{"-tmpdir", dir, "-out", out, "-last-updated", "2026-12-01T00:00:00Z", "-period-days", "30"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run = %d, stderr = %s", code, stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got output
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, data)
	}
	if len(got.PerModel) != 1 || got.PerModel[0].Model != "model-x" {
		t.Fatalf("per_model = %+v", got.PerModel)
	}
}

func TestWritePrivateAtomicReplacesSymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "current.json")
	if err := os.Symlink(victim, out); err != nil {
		t.Fatal(err)
	}
	if err := writePrivateAtomic(out, []byte("{}\n")); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(victim); err != nil || string(b) != "keep" {
		t.Fatalf("victim = %q, %v; want keep", b, err)
	}
	info, err := os.Lstat(out)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, want regular 0600", info.Mode())
	}
}

func writeJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
