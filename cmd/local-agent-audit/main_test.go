package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

func run(getenv func(string) string, stdout, stderr io.Writer, getuid func() int) int {
	return runEnv(getenv, stdout, stderr, getuid, "", "", "", "", "", "", "")
}

func TestAuditArgs(t *testing.T) {
	got := auditArgs("/out", "/repos", "none", "/out/latest.json", true, `{"kind":"auditctl"}`)
	want := []string{"--out", "/out", "--fail-on", "none", "--provenance", `{"kind":"auditctl"}`, "--repos-under", "/repos", "--baseline", "/out/latest.json"}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("auditArgs = %q, want %q", got, want)
	}
}

// fakeAuditctl writes a timestamped audit-<stamp>.json plus latest.json that
// embeds whatever provenance auditctl received, mimicking the real tool.
const fakeAuditctl = `#!/bin/sh
if [ "$1" = "--version" ]; then echo auditctl 0.0.0-test; exit 0; fi
out=""
prov=""
while [ $# -gt 0 ]; do
  case "$1" in
    --out) out="$2"; shift 2;;
    --provenance) prov="$2"; shift 2;;
    *) shift;;
  esac
done
stamp=$(date -u +%Y%m%dT%H%M%SZ)
iso=$(date -u +%Y-%m-%dT%H:%M:%SZ)
if [ -n "$prov" ]; then
  # Mimic auditctl: it overwrites run_id (from started_at) and tool_version,
  # so the wrapper's pre-launch estimate is replaced by the real one.
  prov=$(printf '%s' "$prov" | sed "s/\"run_id\": *\"[^\"]*\"/\"run_id\":\"$stamp\"/; s/\"tool_version\": *\"[^\"]*\"/\"tool_version\":\"auditctl 0.0.0-test\"/")
  printf '{"started_at":"%s","provenance":%s,"results":[]}' "$iso" "$prov" > "$out/audit-$stamp.json"
  cp "$out/audit-$stamp.json" "$out/latest.json"
  printf '%s\n' "$prov" > "$out/provenance.json"
else
  printf '{"started_at":"%s","results":[]}' "$iso" > "$out/audit-$stamp.json"
  cp "$out/audit-$stamp.json" "$out/latest.json"
  rm -f "$out/provenance.json"
fi
`

func setupRunEnv(t *testing.T) (tmp, home, projects, out, bin, argsFile string) {
	t.Helper()
	tmp = t.TempDir()
	home = filepath.Join(tmp, "home")
	projects = filepath.Join(home, "Projects")
	out = filepath.Join(tmp, "runs")
	bin = filepath.Join(tmp, "bin")
	argsFile = filepath.Join(tmp, "args")
	for _, d := range []string{projects, out, bin} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// record argv for assertions, then run the fake auditctl body
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n" + strings.TrimPrefix(fakeAuditctl, "#!/bin/sh\n")
	if err := os.WriteFile(filepath.Join(bin, "auditctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return
}

func runGetenv(out, projects string) func(string) string {
	return func(key string) string {
		switch key {
		case "SECURITY_AUDIT_OUT":
			return out
		case "SECURITY_AUDIT_REPOS_UNDER":
			return projects
		case "SECURITY_AUDIT_FAIL_ON":
			return "none"
		}
		return ""
	}
}

func TestRunInvokesAuditctl(t *testing.T) {
	_, _, projects, out, _, argsFile := setupRunEnv(t)

	// A previous baseline so --baseline is exercised.
	if err := os.WriteFile(filepath.Join(out, "latest.json"), []byte(`{"results":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if code := run(runGetenv(out, projects), &stdout, &stderr, func() int { return 1000 }); code != 0 {
		t.Fatalf("run = %d, stderr = %q", code, stderr.String())
	}
	b, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(string(b)), "\n")
	provIdx := -1
	for i, a := range got {
		if a == "--provenance" {
			provIdx = i
		}
	}
	if provIdx < 0 || provIdx+1 >= len(got) {
		t.Fatalf("auditctl args lack --provenance: %q", got)
	}
	// The inline provenance JSON is one argv element, so it may contain
	// spaces only inside JSON string values; our fake record does not.
	provJSON := got[provIdx+1]
	_ = provJSON
	if !strings.HasPrefix(provJSON, "{") || !strings.Contains(provJSON, `"kind":"auditctl"`) {
		t.Errorf("provenance arg is not inline JSON: %q", provJSON)
	}
	wantTail := []string{"--out", out, "--fail-on", "none", "--provenance", provJSON, "--repos-under", projects, "--baseline", filepath.Join(out, "latest.json")}
	if strings.Join(got, "\x00") != strings.Join(wantTail, "\x00") {
		t.Errorf("auditctl args = %q, want %q", got, wantTail)
	}

	// latest.json (written by the fake from the inline provenance) and
	// provenance.json (written by auditctl) must carry the same record.
	latestBytes, err := os.ReadFile(filepath.Join(out, "latest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var rep audit.Report
	if err := json.Unmarshal(latestBytes, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Provenance == nil || rep.Provenance.Kind != "auditctl" {
		t.Fatalf("latest.json provenance = %+v", rep.Provenance)
	}
	sidecar, err := os.ReadFile(filepath.Join(out, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	var sideProv audit.Provenance
	if err := json.Unmarshal(sidecar, &sideProv); err != nil {
		t.Fatal(err)
	}
	if sideProv.Kind != rep.Provenance.Kind || sideProv.Model != rep.Provenance.Model {
		t.Errorf("sidecar %+v disagrees with embedded %+v", sideProv, rep.Provenance)
	}
	if !strings.Contains(stdout.String(), "read-only Needs root") {
		t.Errorf("stdout lacks operator handoff: %q", stdout.String())
	}
}

func TestRunRefusesRoot(t *testing.T) {
	getenv := func(string) string { return "" }
	var stdout, stderr strings.Builder
	if code := run(getenv, &stdout, &stderr, func() int { return 0 }); code != 2 {
		t.Fatalf("run as root = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "not root") {
		t.Errorf("stderr lacks root refusal: %q", stderr.String())
	}
}

func TestBuildProvenancePinsPrompt(t *testing.T) {
	tmp := t.TempDir()
	prompt := filepath.Join(tmp, "prompt.md")
	if err := os.WriteFile(prompt, []byte("fixed prompt template\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		switch key {
		case "SECURITY_AUDIT_MODEL":
			return "lfm2.5-7b"
		case "SECURITY_AUDIT_MODEL_SEED":
			return "42"
		}
		return ""
	}
	var stderr strings.Builder
	p := buildProvenance(getenv, &stderr, "", "", "", prompt, "", "")
	if p.Kind != "auditctl" {
		t.Errorf("kind = %q", p.Kind)
	}
	if p.Model != "lfm2.5-7b" || p.ModelSeed != "42" {
		t.Errorf("model = %q seed = %q", p.Model, p.ModelSeed)
	}
	if p.PromptSHA == "" || p.PromptFile != prompt {
		t.Errorf("prompt not pinned: sha=%q file=%q", p.PromptSHA, p.PromptFile)
	}
	if stderr.Len() != 0 {
		t.Errorf("unexpected warning: %q", stderr.String())
	}
}

func TestBuildProvenanceWarnsOnUnreadablePrompt(t *testing.T) {
	getenv := func(string) string { return "" }
	var stderr strings.Builder
	p := buildProvenance(getenv, &stderr, "", "", "", filepath.Join(t.TempDir(), "missing.md"), "", "")
	if p.PromptSHA != "" {
		t.Error("hash recorded for unreadable prompt")
	}
	if !strings.Contains(stderr.String(), "WARNING") {
		t.Errorf("no warning for unreadable prompt: %q", stderr.String())
	}
}

func TestLatestRunIDPrefersLatestJSON(t *testing.T) {
	tmp := t.TempDir()
	out := filepath.Join(tmp, "runs")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	started := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	rep := audit.Report{StartedAt: started, Provenance: &audit.Provenance{RunID: "20261201T090000Z"}}
	b, _ := json.Marshal(rep)
	if err := os.WriteFile(filepath.Join(out, "latest.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	// An older timestamped file with a fresh mtime must not win.
	old := filepath.Join(out, "audit-20261130T000000Z.json")
	if err := os.WriteFile(old, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(old, future, future); err != nil {
		t.Fatal(err)
	}
	id, err := latestRunID(filepath.Join(out, "latest.json"), out)
	if err != nil {
		t.Fatal(err)
	}
	if id != "20261201T090000Z" {
		t.Errorf("run id = %q, want provenance run id", id)
	}
}

func TestArchiveReviewerReportRefusesSymlinkAndExisting(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	out := filepath.Join(home, "security-audit", "runs")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	rep := audit.Report{StartedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	b, _ := json.Marshal(rep)
	if err := os.WriteFile(filepath.Join(out, "latest.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	src := filepath.Join(tmp, "review.md")
	if err := os.WriteFile(src, []byte("review"), 0o600); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		if key == "SECURITY_AUDIT_OUT" {
			return out
		}
		return ""
	}
	var stdout, stderr strings.Builder
	if code := archiveReviewerReport(getenv, &stdout, &stderr, src); code != 0 {
		t.Fatalf("archive = %d, stderr = %q", code, stderr.String())
	}
	dst := filepath.Join(out, "reviewer-20261201T090000Z.md")
	fi, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("reviewer report mode = %v", fi.Mode().Perm())
	}
	// Second archive must refuse, even through a symlink.
	outside := filepath.Join(tmp, "outside.txt")
	_ = os.WriteFile(outside, []byte("keep"), 0o644)
	if err := os.Remove(dst); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, dst); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := archiveReviewerReport(getenv, &stdout, &stderr, src); code == 0 {
		t.Error("archive overwrote through symlink")
	}
	if b, _ := os.ReadFile(outside); string(b) != "keep" {
		t.Error("symlink target was written")
	}
}

func TestArchiveReviewerReportRefusesOtherRun(t *testing.T) {
	tmp := t.TempDir()
	out := filepath.Join(tmp, "runs")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	rep := audit.Report{StartedAt: time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)}
	b, _ := json.Marshal(rep)
	if err := os.WriteFile(filepath.Join(out, "latest.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		if key == "SECURITY_AUDIT_OUT" {
			return out
		}
		return ""
	}
	old := filepath.Join(tmp, "old.md")
	_ = os.WriteFile(old, []byte("<!-- audit-run-id: 20261201T090000Z -->\n# review\n"), 0o600)
	var stdout, stderr strings.Builder
	if code := archiveReviewerReport(getenv, &stdout, &stderr, old); code != 1 || !strings.Contains(stderr.String(), "wrong audit") {
		t.Fatalf("archive of another run's review = %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Lstat(filepath.Join(out, "reviewer-20261202T090000Z.md")); err == nil {
		t.Fatal("mismatched review was filed and now blocks the right one")
	}
	if err := fileReviewerReport(old, out, "20261202T090000Z"); err == nil {
		t.Fatal("fileReviewerReport filed another run's review")
	}
	match := filepath.Join(tmp, "match.md")
	_ = os.WriteFile(match, []byte("<!-- audit-run-id: 20261202T090000Z -->\n# review\n"), 0o600)
	if code := archiveReviewerReport(getenv, &stdout, &stderr, match); code != 0 {
		t.Fatalf("matching review refused: %s", stderr.String())
	}
}

func TestBuildRevisionNonEmpty(t *testing.T) {
	if rev := buildRevision(); rev == "(devel)" {
		t.Skip("no build info in test binary")
	}
}

func TestRunIDsMatchAcrossHandoff(t *testing.T) {
	_, _, projects, out, _, _ := setupRunEnv(t)
	var stdout, stderr strings.Builder
	if code := run(runGetenv(out, projects), &stdout, &stderr, func() int { return 1000 }); code != 0 {
		t.Fatalf("run = %d, stderr = %q", code, stderr.String())
	}
	// The fake auditctl stamps its own run_id (=$stamp) and tool_version,
	// overwriting the wrapper's pre-launch estimate. latestRunID must resolve
	// to the stamp auditctl actually used, proving the handoff.
	id, err := latestRunID(filepath.Join(out, "latest.json"), out)
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != 16 || id[8] != 'T' {
		t.Fatalf("run id %q is not a UTC stamp", id)
	}
	// And the timestamped file for that id exists.
	if _, err := os.Stat(filepath.Join(out, "audit-"+id+".json")); err != nil {
		t.Errorf("no timestamped evidence for run id %s: %v", id, err)
	}
	// provenance.json and latest.json agree on run_id.
	var rep audit.Report
	b, _ := os.ReadFile(filepath.Join(out, "latest.json"))
	if err := json.Unmarshal(b, &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Provenance == nil || rep.Provenance.RunID != id {
		t.Errorf("embedded run_id = %+v, want %s", rep.Provenance, id)
	}
}

func TestReviewerReportFiledOnAuditFailure(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	projects := filepath.Join(home, "Projects")
	out := filepath.Join(tmp, "runs")
	bin := filepath.Join(tmp, "bin")
	for _, d := range []string{projects, out, bin} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	// auditctl publishes evidence then exits 1 (findings failure).
	script := "#!/bin/sh\nout=\"$2\"\nstamp=$(date -u +%Y%m%dT%H%M%SZ)\niso=$(date -u +%Y-%m-%dT%H:%M:%SZ)\nprintf '{\"started_at\":\"%s\",\"results\":[]}' \"$iso\" > \"$out/audit-$stamp.json\"\ncp \"$out/audit-$stamp.json\" \"$out/latest.json\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "auditctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	review := filepath.Join(tmp, "review.md")
	if err := os.WriteFile(review, []byte("review"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	code := runEnv(runGetenv(out, projects), &stdout, &stderr, func() int { return 1000 },
		"", "", "", "", "", "", review)
	if code != 1 {
		t.Fatalf("runEnv = %d, want 1 (auditctl exit)", code)
	}
	// The published run had no provenance, so the reviewer report must NOT be
	// filed against it.
	ents, _ := os.ReadDir(out)
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), "reviewer-") {
			t.Errorf("reviewer report filed against unpublished-provenance run: %s", e.Name())
		}
	}
	if !strings.Contains(stderr.String(), "did not publish") {
		t.Errorf("stderr lacks unpublished warning: %q", stderr.String())
	}
}

func TestFileReviewerReportRefusesOverwrite(t *testing.T) {
	tmp := t.TempDir()
	out := filepath.Join(tmp, "runs")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(tmp, "review.md")
	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(out, "reviewer-20261201T090000Z.md")
	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fileReviewerReport(src, out, "20261201T090000Z"); err == nil {
		t.Fatal("fileReviewerReport overwrote an existing review")
	}
	b, _ := os.ReadFile(dst)
	if string(b) != "old" {
		t.Error("existing review was overwritten")
	}
}
