package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

func TestWritePrivateReplacesSymlinkAndMode(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	_ = os.WriteFile(victim, []byte("keep"), 0o644)
	link := filepath.Join(dir, "latest.json")
	if err := os.Symlink(victim, link); err != nil {
		t.Skip(err)
	}
	if err := writePrivate(link, []byte("report")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(victim); string(b) != "keep" {
		t.Error("write followed the symlink")
	}
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink != 0 || fi.Mode().Perm() != 0o600 {
		t.Errorf("report is not a private regular file: %v %v", fi.Mode(), err)
	}
}

func TestWriteArchivesBaseline(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	rep := &audit.Report{StartedAt: now, FinishedAt: now, Results: []audit.Result{}}
	base := &audit.Report{StartedAt: now.Add(-time.Hour), Results: []audit.Result{{
		ID: "sys.old", Title: "old", Category: "system", Status: audit.StatusFail,
		Findings: []audit.Finding{{Severity: audit.SevHigh, Title: "old finding", Location: "a"}},
	}}}
	d := audit.Diff{Baseline: "latest.json", New: []audit.Change{}, Resolved: []audit.Change{}}
	if err := write(dir, rep, &d, audit.SevLow, base); err != nil {
		t.Fatal(err)
	}

	stamp := now.Format("20060102T150405Z")
	wantBaseline := "baseline-" + stamp + ".json"
	var got audit.Diff
	b, err := os.ReadFile(filepath.Join(dir, "diff-"+stamp+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Baseline != wantBaseline {
		t.Errorf("diff baseline = %q, want %q", got.Baseline, wantBaseline)
	}
	bb, err := os.ReadFile(filepath.Join(dir, wantBaseline))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(bb), "old finding") {
		t.Error("archived baseline does not contain the baseline report")
	}
	latest, err := os.ReadFile(filepath.Join(dir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(latest), "old finding") {
		t.Error("latest.json was not replaced by the current report")
	}
}
