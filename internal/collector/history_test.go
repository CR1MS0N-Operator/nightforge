package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestHistoryDirHonoursDataDirEnv guards the 2026-10-19 fix (bead
// nightforge-aaj): health snapshots must land in a directory that exists.
// The path used to be hardcoded to $HOME/Github/nightforge/data/history,
// and ~/Github does not exist on this workstation, so every snapshot was
// written into a tree that was never read back.
//
// The env var must be read per call, not at package init — resolving it once
// at init makes the override silently ineffective.
func TestHistoryDirHonoursDataDirEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NIGHTFORGE_DATA_DIR", dir)

	want := filepath.Join(dir, "history")
	if got := historyDir(); got != want {
		t.Errorf("historyDir() = %q, want %q", got, want)
	}
}

// TestHistoryDirDefaultFallback pins the fallback used when
// NIGHTFORGE_DATA_DIR is unset: $HOME/nightforge/data/history, matching the
// convention the shell scripts in scripts/harness/ already use.
func TestHistoryDirDefaultFallback(t *testing.T) {
	t.Setenv("NIGHTFORGE_DATA_DIR", "")

	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("no home directory: %v", err)
	}
	want := filepath.Join(home, "nightforge", "data", "history")
	if got := historyDir(); got != want {
		t.Errorf("historyDir() = %q, want %q", got, want)
	}
}

func TestGetHistoryCapsLinesAndSkipsSymlinks(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NIGHTFORGE_DATA_DIR", dataDir)
	history := filepath.Join(dataDir, "history")
	if err := os.MkdirAll(history, 0o700); err != nil {
		t.Fatal(err)
	}

	name := "health-" + time.Now().Format("2006-01-02") + ".jsonl"
	var contents []byte
	for i := 0; i < maxHistoryLinesPerFile+10; i++ {
		contents = append(contents, []byte(fmt.Sprintf(`{"timestamp":"2026-12-13T00:%02d:%02dZ","health":{"cpu_percent":1}}`+"\n", i/60, i%60))...)
	}
	if err := os.WriteFile(filepath.Join(history, name), contents, 0o600); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.jsonl")
	if err := os.WriteFile(outside, []byte(`{"timestamp":"2099-01-01T00:00:00Z","health":{"cpu_percent":99}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkName := "health-" + time.Now().Format("2006-01-02") + "-linked.jsonl"
	if err := os.Symlink(outside, filepath.Join(history, linkName)); err != nil {
		t.Fatal(err)
	}

	points := GetHistory(0)
	if len(points) != maxHistoryLinesPerFile {
		t.Fatalf("len(GetHistory) = %d, want cap %d", len(points), maxHistoryLinesPerFile)
	}
	for _, point := range points {
		if point.Timestamp == "2099-01-01T00:00:00Z" {
			t.Fatal("GetHistory followed a symlinked history file")
		}
	}
}
