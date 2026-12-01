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
	baselineJSON := []byte(`{"tool":"auditctl","results":[{"id":"sys.old","findings":[{"title":"old finding"}]}],"diff":{"baseline":"previous"}}`)
	d := audit.Diff{Baseline: "latest.json", New: []audit.Change{}, Resolved: []audit.Change{}}
	if err := write(dir, rep, &d, audit.SevLow, baselineJSON); err != nil {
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
	if string(bb) != string(baselineJSON) {
		t.Error("archived baseline is not the exact baseline JSON")
	}
	latest, err := os.ReadFile(filepath.Join(dir, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(latest), "old finding") {
		t.Error("latest.json was not replaced by the current report")
	}
}

func TestParseProvenanceFileAndInline(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "prov.json")
	if err := os.WriteFile(f, []byte(`{"kind":"deep-dive","model":"lfm","model_seed":"1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := parseProvenance(f)
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != "deep-dive" || p.Model != "lfm" || p.ModelSeed != "1" {
		t.Errorf("file provenance = %+v", p)
	}
	p2, err := parseProvenance(`{"kind":"auditctl"}`)
	if err != nil {
		t.Fatal(err)
	}
	if p2.Kind != "auditctl" {
		t.Errorf("inline provenance = %+v", p2)
	}
	if _, err := parseProvenance(`{bad json`); err == nil {
		t.Error("bad JSON accepted")
	}
}
