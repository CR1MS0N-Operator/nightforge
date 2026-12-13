package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePipelineFixture(t *testing.T, dir string) {
	t.Helper()
	files := map[string]string{
		"failures/failures.json": `{
			"failures": [],
			"categories": [{"id":"rate-limit","label":"Rate limit","severity":"high","count":3}],
			"total_failures": 3,
			"last_updated": "2026-12-01T08:00:00Z"
		}`,
		"proposals/proposals.json": `{
			"proposals": [{"id":"prop-1","title":"Add retries","impact":"high","effort":"low","status":"pending"}],
			"total_proposals": 1,
			"last_updated": "2026-12-01T08:05:00Z"
		}`,
		"gates/gates.json": `{
			"gates": [
				{"id":"syntax","name":"Syntax check","status":"PASS","pass_count":4,"fail_count":0,"total_evaluated":4},
				{"id":"tests","name":"Go tests","status":"FAIL","pass_count":1,"fail_count":2,"total_evaluated":3}
			],
			"total_proposals_evaluated": 1,
			"last_updated": "2026-12-01T08:10:00Z"
		}`,
		"snapshots/snapshot-log.json": `{
			"snapshots": [{"name":"snap-1","timestamp":"2026-12-01T08:15:00Z","label":"baseline","type":"config"}],
			"rollbacks": []
		}`,
		"tokens/current.json": `{
			"last_updated": "2026-12-01T08:20:00Z",
			"period_days": 30,
			"totals": {"total_tokens_in":300,"total_tokens_out":100,"total_cost_usd":1.5,"total_sessions":2},
			"per_model": [
				{"model":"model-b","tokens_in":200,"tokens_out":75,"cost_usd":1.0,"requests":5,"sessions":1,"provider":"beta"},
				{"model":"model-a","tokens_in":100,"tokens_out":25,"cost_usd":0.5,"requests":3,"sessions":1,"provider":"alpha"}
			]
		}`,
	}
	for rel, contents := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func useDataDir(tb testing.TB, dir string) {
	tb.Helper()
	tb.Setenv(dataDirEnv, dir)
	SetDataDir("")
	tb.Cleanup(func() { SetDataDir("") })
}

func TestPipelinePathsUseDataDirEnv(t *testing.T) {
	dir := t.TempDir()
	useDataDir(t, dir)

	paths := pipelinePaths()
	if paths.DataDir != dir {
		t.Fatalf("DataDir = %q, want %q", paths.DataDir, dir)
	}
	wantFailures := filepath.Join(dir, "failures", "failures.json")
	if paths.Failures != wantFailures {
		t.Errorf("Failures = %q, want %q", paths.Failures, wantFailures)
	}
	wantTokens := filepath.Join(dir, "tokens", "current.json")
	if paths.Tokens != wantTokens {
		t.Errorf("Tokens = %q, want %q", paths.Tokens, wantTokens)
	}
}

func TestDataDirEnvOverridesConfiguredDir(t *testing.T) {
	envDir := t.TempDir()
	configDir := t.TempDir()
	t.Setenv(dataDirEnv, envDir)
	SetDataDir(configDir)
	t.Cleanup(func() { SetDataDir("") })

	if got := nfDataDir(); got != envDir {
		t.Errorf("nfDataDir() = %q, want env dir %q", got, envDir)
	}
}

func TestSetDataDirUsedWhenEnvUnset(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv(dataDirEnv, "")
	SetDataDir(configDir)
	t.Cleanup(func() { SetDataDir("") })

	if got := nfDataDir(); got != configDir {
		t.Errorf("nfDataDir() = %q, want configured dir %q", got, configDir)
	}
}

func TestPipelineCollectorsReadRepoOutputs(t *testing.T) {
	dir := t.TempDir()
	writePipelineFixture(t, dir)
	useDataDir(t, dir)

	layers := GetLayers()
	statusByID := make(map[int]string)
	for _, layer := range layers {
		statusByID[layer.ID] = layer.Status
	}
	for _, id := range []int{4, 5, 6, 7, 8} {
		if statusByID[id] != "implemented" {
			t.Errorf("layer %d status = %q, want implemented", id, statusByID[id])
		}
	}
	for _, id := range []int{9, 10} {
		if statusByID[id] != "not_implemented" {
			t.Errorf("layer %d status = %q, want not_implemented", id, statusByID[id])
		}
	}

	failures := GetFailureReports()
	if len(failures) != 1 {
		t.Fatalf("GetFailureReports() len = %d, want 1", len(failures))
	}
	if failures[0].ID != "rate-limit" || failures[0].Category != "Rate limit" || failures[0].Count != 3 {
		t.Errorf("unexpected failure report: %+v", failures[0])
	}
	if !strings.Contains(failures[0].Summary, "high") {
		t.Errorf("failure summary = %q, want severity", failures[0].Summary)
	}

	proposals := GetProposals()
	if len(proposals) != 1 {
		t.Fatalf("GetProposals() len = %d, want 1", len(proposals))
	}
	if proposals[0].ImpactScore != 3 || proposals[0].EffortScore != 1 {
		t.Errorf("proposal scores = impact %d effort %d, want 3/1", proposals[0].ImpactScore, proposals[0].EffortScore)
	}

	gates := GetGates()
	if len(gates) != 2 {
		t.Fatalf("GetGates() len = %d, want 2", len(gates))
	}
	if gates[0].Status != "PASS" {
		t.Errorf("gate[0].Status = %q, want PASS", gates[0].Status)
	}
	if gates[1].Status != "FAIL" || !strings.Contains(gates[1].Error, "2 gate checks failed") {
		t.Errorf("gate[1] = %+v, want FAIL with error", gates[1])
	}
	if gates[0].PassCount != 4 || gates[0].FailCount != 0 || gates[0].TotalEvaluated != 4 {
		t.Errorf("gate[0] counts = %+v, want pass=4 fail=0 evaluated=4", gates[0])
	}
	if gates[1].PassCount != 1 || gates[1].FailCount != 2 || gates[1].TotalEvaluated != 3 {
		t.Errorf("gate[1] counts = %+v, want pass=1 fail=2 evaluated=3", gates[1])
	}

	snapshots := GetSnapshots()
	if len(snapshots) != 1 {
		t.Fatalf("GetSnapshots() len = %d, want 1", len(snapshots))
	}
	if snapshots[0].ID != "snap-1" || snapshots[0].Timestamp != "2026-12-01T08:15:00Z" {
		t.Errorf("unexpected snapshot: %+v", snapshots[0])
	}
	if snapshots[0].Path != filepath.Join(dir, "snapshots", "snap-1") {
		t.Errorf("snapshot path = %q", snapshots[0].Path)
	}
}

func TestGetUsageReadsTokenTrackerOutput(t *testing.T) {
	dir := t.TempDir()
	writePipelineFixture(t, dir)
	useDataDir(t, dir)

	records := GetUsage()
	if len(records) != 2 {
		t.Fatalf("GetUsage() len = %d, want 2", len(records))
	}
	// Sorted by provider: alpha before beta.
	first, second := records[0], records[1]
	if first.Provider != "alpha" || first.Model != "model-a" || first.Period != "month" {
		t.Errorf("unexpected first usage record: %+v", first)
	}
	if first.TokensIn != 100 || first.TokensOut != 25 || first.Cost != 0.5 || first.Requests != 3 || first.Sessions != 1 || first.RequestCount != 1 {
		t.Errorf("unexpected first usage values: %+v", first)
	}
	if second.Provider != "beta" || second.Model != "model-b" {
		t.Errorf("unexpected second usage record: %+v", second)
	}
}

func TestGetUsageReturnsEmptyWithoutPipelineOutput(t *testing.T) {
	dir := t.TempDir()
	useDataDir(t, dir)

	if records := GetUsage(); len(records) != 0 {
		t.Fatalf("GetUsage() = %+v, want empty slice", records)
	}
}

func TestLayerStatusUsesLastUpdated(t *testing.T) {
	dir := t.TempDir()
	writePipelineFixture(t, dir)
	useDataDir(t, dir)

	for _, layer := range GetLayers() {
		if layer.ID == 4 && layer.LastRun != "2026-12-01T08:00:00Z" {
			t.Errorf("L4 LastRun = %q, want pipeline last_updated", layer.LastRun)
		}
	}
}

func TestGetGatesMarksUnevaluatedPassAsSkip(t *testing.T) {
	dir := t.TempDir()
	gatesDir := filepath.Join(dir, "gates")
	if err := os.MkdirAll(gatesDir, 0755); err != nil {
		t.Fatal(err)
	}
	contents := `{"gates":[{"id":"G1","name":"Impact","status":"pass","pass_count":0,"fail_count":0,"total_evaluated":0}],"proposal_results":[],"total_proposals_evaluated":0,"last_updated":"2026-12-01T08:10:00Z"}`
	if err := os.WriteFile(filepath.Join(gatesDir, "gates.json"), []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	useDataDir(t, dir)

	gates := GetGates()
	if len(gates) != 1 {
		t.Fatalf("GetGates() len = %d, want 1", len(gates))
	}
	if gates[0].Status != "SKIP" {
		t.Errorf("gate status = %q, want SKIP", gates[0].Status)
	}
	if gates[0].TotalEvaluated != 0 {
		t.Errorf("gate TotalEvaluated = %d, want 0", gates[0].TotalEvaluated)
	}
}

func TestLayerSevenUsesSnapshotDirFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "snapshots", "snap-1"), 0755); err != nil {
		t.Fatal(err)
	}
	useDataDir(t, dir)

	status, lastRun := "", ""
	for _, layer := range GetLayers() {
		if layer.ID == 7 {
			status, lastRun = layer.Status, layer.LastRun
		}
	}
	if status != "implemented" {
		t.Errorf("L7 status = %q, want implemented", status)
	}
	if lastRun == "" || lastRun == "never" {
		t.Errorf("L7 LastRun = %q, want snapshot timestamp", lastRun)
	}
	if snapshots := GetSnapshots(); len(snapshots) != 1 {
		t.Errorf("GetSnapshots() len = %d, want 1", len(snapshots))
	}
}

func TestLayerSevenIgnoresMalformedSnapshotLog(t *testing.T) {
	dir := t.TempDir()
	snapshotsDir := filepath.Join(dir, "snapshots")
	if err := os.MkdirAll(filepath.Join(snapshotsDir, "snap-1"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(snapshotsDir, "snapshot-log.json"), []byte("{not json"), 0644); err != nil {
		t.Fatal(err)
	}
	useDataDir(t, dir)

	status, lastRun := "", ""
	for _, layer := range GetLayers() {
		if layer.ID == 7 {
			status, lastRun = layer.Status, layer.LastRun
		}
	}
	if status != "implemented" {
		t.Errorf("L7 status = %q, want implemented", status)
	}
	snapshots := GetSnapshots()
	if len(snapshots) != 1 {
		t.Fatalf("GetSnapshots() len = %d, want 1", len(snapshots))
	}
	if lastRun != snapshots[0].Timestamp {
		t.Errorf("L7 LastRun = %q, want snapshot timestamp %q", lastRun, snapshots[0].Timestamp)
	}
}

func TestGetSnapshotsRejectsTraversalNames(t *testing.T) {
	root := t.TempDir()
	t.Setenv("NIGHTFORGE_DATA_DIR", root)
	useDataDir(t, root)

	snapshotsDir := filepath.Join(root, "snapshots")
	if err := os.MkdirAll(snapshotsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(snapshotsDir, "snapshot-log.json")
	logJSON := `{"snapshots":[{"name":"valid","timestamp":"2026-12-01T00:00:00Z"},{"name":"../outside","timestamp":"2026-12-02T00:00:00Z"},{"name":"","timestamp":"2026-12-03T00:00:00Z"}]}`
	if err := os.WriteFile(logPath, []byte(logJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(snapshotsDir, "valid"), 0o700); err != nil {
		t.Fatal(err)
	}

	snapshots := GetSnapshots()
	if len(snapshots) != 1 || snapshots[0].ID != "valid" {
		t.Fatalf("snapshots = %+v, want only valid", snapshots)
	}
}

func TestReadJSONFileRejectsOversizedPipelineArtifact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge.json")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxPipelineJSONBytes + 1); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	var dst map[string]any
	if readJSONFile(path, &dst) {
		t.Fatal("oversized pipeline artifact was accepted")
	}
}

func TestGetSnapshotsComputesSizes(t *testing.T) {
	dir := t.TempDir()
	snapshotDir := filepath.Join(dir, "snapshots", "snap-1")
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		t.Fatal(err)
	}
	contents := strings.Repeat("x", 1234)
	if err := os.WriteFile(filepath.Join(snapshotDir, "config.lua"), []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
	log := `{"snapshots":[{"name":"snap-1","timestamp":"2026-12-01T08:15:00Z","label":"baseline","type":"snapshot"}],"rollbacks":[]}`
	if err := os.WriteFile(filepath.Join(dir, "snapshots", "snapshot-log.json"), []byte(log), 0644); err != nil {
		t.Fatal(err)
	}
	useDataDir(t, dir)

	snapshots := GetSnapshots()
	if len(snapshots) != 1 {
		t.Fatalf("GetSnapshots() len = %d, want 1", len(snapshots))
	}
	if snapshots[0].Size != int64(len(contents)) {
		t.Errorf("snapshot size = %d, want %d", snapshots[0].Size, len(contents))
	}
}

func BenchmarkGetLayersWithSnapshots(b *testing.B) {
	dir := b.TempDir()
	entries := make([]string, 0, 50)
	for i := 0; i < 50; i++ {
		name := fmt.Sprintf("snap-%03d", i)
		snapshotDir := filepath.Join(dir, "snapshots", name)
		if err := os.MkdirAll(snapshotDir, 0755); err != nil {
			b.Fatal(err)
		}
		for j := 0; j < 10; j++ {
			if err := os.WriteFile(filepath.Join(snapshotDir, fmt.Sprintf("file-%d.lua", j)), []byte(strings.Repeat("x", 500)), 0644); err != nil {
				b.Fatal(err)
			}
		}
		entries = append(entries, fmt.Sprintf(`{"name":%q,"timestamp":"2026-12-01T08:15:00Z","label":"baseline","type":"snapshot"}`, name))
	}
	log := `{"snapshots":[` + strings.Join(entries, ",") + `],"rollbacks":[]}`
	if err := os.WriteFile(filepath.Join(dir, "snapshots", "snapshot-log.json"), []byte(log), 0644); err != nil {
		b.Fatal(err)
	}
	useDataDir(b, dir)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if layers := GetLayers(); len(layers) == 0 {
			b.Fatal("GetLayers returned no layers")
		}
	}
}

func TestLastRunFromFileInvalidatesOnRewrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "failures.json")
	first := `{"failures":[],"last_updated":"2026-12-01T08:00:00Z"}`
	if err := os.WriteFile(path, []byte(first), 0644); err != nil {
		t.Fatal(err)
	}
	if got := lastRunFromFile(path); got != "2026-12-01T08:00:00Z" {
		t.Fatalf("lastRunFromFile() = %q, want first timestamp", got)
	}

	second := `{"failures":[{"category":"timeout"}],"last_updated":"2026-12-02T08:00:00Z"}`
	if err := os.WriteFile(path, []byte(second), 0644); err != nil {
		t.Fatal(err)
	}
	if got := lastRunFromFile(path); got != "2026-12-02T08:00:00Z" {
		t.Fatalf("lastRunFromFile() after rewrite = %q, want second timestamp", got)
	}
}
