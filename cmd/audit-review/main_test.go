package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

func testReport(t *testing.T, dir string) string {
	t.Helper()
	rep := audit.Report{
		Tool: "auditctl", SchemaVersion: "1", StartedAt: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
		Results: []audit.Result{
			{ID: "sys.ssh-identity", Title: "SSH keys", Category: "system", Status: audit.StatusFail, Findings: []audit.Finding{
				{Severity: audit.SevHigh, Title: "Private key has no passphrase", Location: ".ssh/id_ed25519", Detail: "KDF none", Remediation: "ssh-keygen -p -f /home/u/.ssh/id_ed25519"},
			}},
			{ID: "sys.firewall", Title: "Firewall", Category: "system", Status: audit.StatusSkip, Summary: "needs root"},
			{ID: "repo.secrets", Title: "Secrets", Category: "repo", Target: "/p/app", Status: audit.StatusFail, Findings: []audit.Finding{
				{Severity: audit.SevMedium, Title: "Credential pattern in a tracked file", Location: "internal/x/testdata/a.json", Detail: "rules assigned-secret"},
				{Severity: audit.SevMedium, Title: "Credential pattern in a tracked file", Location: "internal/client/config.go", Detail: "rules assigned-secret"},
				{Severity: audit.SevLow, Title: "Credential pattern in a tracked file", Location: "docs/setup.md", Detail: "rules url-credentials"},
			}},
		},
		RootCommands: []audit.RootCommand{{Area: "firewall", Command: "sudo nft list ruleset"}},
	}
	b, _ := json.Marshal(rep)
	p := filepath.Join(dir, "latest.json")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	d := audit.Diff{Baseline: "baseline-x.json",
		New:      []audit.Change{{Check: "repo.secrets", Target: "/p/app", Finding: rep.Results[2].Findings[1]}},
		Resolved: []audit.Change{{Check: "sys.ssh-identity", Finding: audit.Finding{Severity: audit.SevHigh, Title: "Old key", Location: ".ssh/id_rsa"}}},
	}
	db, _ := json.Marshal(d)
	if err := os.WriteFile(filepath.Join(dir, "diff-20261206T120000Z.json"), db, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func makeKit(t *testing.T, chunk int) (string, *Manifest) {
	t.Helper()
	dir := t.TempDir()
	rp := testReport(t, dir)
	m, files, err := buildKit(rp, "", chunk)
	if err != nil {
		t.Fatal(err)
	}
	kit := filepath.Join(dir, "kit")
	if err := writeKit(kit, m, files); err != nil {
		t.Fatal(err)
	}
	return kit, m
}

func TestBuildKitDeterministicAndChunked(t *testing.T) {
	dir := t.TempDir()
	rp := testReport(t, dir)
	m1, f1, err := buildKit(rp, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	m2, f2, _ := buildKit(rp, "", 2)
	j1, _ := json.Marshal(m1)
	j2, _ := json.Marshal(m2)
	if !bytes.Equal(j1, j2) || len(f1) != len(f2) {
		t.Fatal("kit is not deterministic")
	}
	for k := range f1 {
		if !bytes.Equal(f1[k], f2[k]) {
			t.Fatalf("%s differs between builds", k)
		}
	}
	if m1.RunID != "20261206T120000Z" || m1.Diff != "diff-20261206T120000Z.json" {
		t.Fatalf("run id %q diff %q", m1.RunID, m1.Diff)
	}
	// 1 ssh finding + 3 repo findings split 2+1: three chunks, never mixing checks.
	if len(m1.Chunks) != 3 || m1.Chunks[0].Check != "sys.ssh-identity" || len(m1.Chunks[1].IDs) != 2 || len(m1.Chunks[2].IDs) != 1 {
		t.Fatalf("chunks = %+v", m1.Chunks)
	}
	if m1.Findings[1].Hint != "test or fixture path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)" || m1.Findings[2].Hint != "" ||
		m1.Findings[3].Hint != "documentation path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)" || m1.Findings[0].Hint != "" {
		t.Fatalf("hints = %q %q %q", m1.Findings[1].Hint, m1.Findings[2].Hint, m1.Findings[3].Hint)
	}
	if m1.Findings[2].Change != "new" || m1.Findings[1].Change != "" {
		t.Fatal("diff New not marked on the matching finding")
	}
	if strings.Contains(string(f1["chunk-001.txt"]), "ssh-keygen") {
		t.Fatal("remediation leaked into the model prompt")
	}
}

func TestPathHint(t *testing.T) {
	for _, c := range []struct {
		loc, detail string
		inRepo      bool
		want        string
	}{
		{".local/share/devin/cli/summaries/history_1.md", "rules openai-key at line(s) 3", false, ""},
		{"README.md", "rules assigned-secret at line(s) 4", true, "documentation path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"},
		{"pkg/foo_test.go", "rule url-credentials in an added line", true, "test or fixture path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"},
		{"worktrees/a/tests/app.test.ts", "rules private-key at line(s) 737", false, "test or fixture path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"},
		{"tests/x.ts", "rules assigned-secret,openai-key at line(s) 1", true, "test or fixture path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"},
		{"tests/compose.yml", "host networking bypasses published-port scoping", true, ""},
	} {
		if got := pathHint(c.loc, c.detail, c.inRepo); got != c.want {
			t.Errorf("pathHint(%q, %q) = %q, want %q", c.loc, c.detail, got, c.want)
		}
	}
}

func TestWriteKitRefusesExisting(t *testing.T) {
	kit, m := makeKit(t, 12)
	if err := writeKit(kit, m, nil); err == nil {
		t.Fatal("overwrote an existing kit")
	}
}

func TestParseLabels(t *testing.T) {
	reply := "<think>F0001 | CLEAN | thinking</think>\n" +
		"Here are the labels:\n" +
		"- **F0001** | **CONFIRMED** | key has no passphrase\n" +
		"F0002: clean - testdata path\n" +
		"`F0003 | unverified`\n" +
		"F0001 | CLEAN | duplicate ignored\n" +
		"F0099 | CONFIRMED | not in this chunk\n" +
		"F0004 | MAYBE | invalid label\n"
	got := parseLabels(reply, []string{"F0001", "F0002", "F0003", "F0004"})
	want := map[string][2]string{
		"F0001": {"CONFIRMED", "key has no passphrase"},
		"F0002": {"CLEAN", "testdata path"},
		"F0003": {"UNVERIFIED", ""},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
}

type fakeModel struct {
	calls    int
	replies  func(user string) string
	err      error
	onSystem func(string)
}

func (f *fakeModel) complete(system, user string) (string, error) {
	f.calls++
	if f.onSystem != nil {
		f.onSystem(system)
		return f.replies(user), nil
	}
	if system != systemPrompt {
		return "", errors.New("wrong system prompt")
	}
	if f.err != nil {
		return "", f.err
	}
	return f.replies(user), nil
}

func TestLabelKitRetryMissingAndResume(t *testing.T) {
	kit, m := makeKit(t, 12)
	fm := &fakeModel{replies: func(user string) string {
		switch {
		case strings.Contains(user, "F0001"):
			return "F0001 | CONFIRMED | no passphrase"
		case strings.Contains(user, "F0002") && strings.Contains(user, "F0003"):
			return "F0002 | CLEAN | testdata" // F0003 and F0004 omitted
		case strings.Contains(user, "F0003"):
			return "F0003 | UNVERIFIED | normal source" // single-finding retry answers
		default:
			return "no idea" // F0004 retry gives nothing usable
		}
	}}
	raw := filepath.Join(kit, "raw-test")
	os.MkdirAll(raw, 0o700)
	l, err := labelKit(kit, raw, m, fm, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Label{}
	for _, x := range l.Labels {
		got[x.ID] = x
	}
	if got["F0001"].Label != "CONFIRMED" || got["F0002"].Label != "CLEAN" ||
		got["F0003"].Source != "retry" || got["F0004"].Source != "missing" || got["F0004"].Label != "UNVERIFIED" {
		t.Fatalf("labels = %+v", l.Labels)
	}
	if fm.calls != 4 {
		t.Fatalf("calls = %d, want 4 (two chunks, two single-finding retries)", fm.calls)
	}
	fm.calls = 0
	if _, err := labelKit(kit, raw, m, fm, io.Discard); err != nil || fm.calls != 0 {
		t.Fatalf("resume re-asked the model %d times (err %v)", fm.calls, err)
	}
}

func TestLabelKitRejectsTamperedChunk(t *testing.T) {
	kit, m := makeKit(t, 12)
	os.Chmod(filepath.Join(kit, "chunk-001.txt"), 0o600)
	if err := os.WriteFile(filepath.Join(kit, "chunk-001.txt"), []byte("tampered"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := labelKit(kit, t.TempDir(), m, &fakeModel{replies: func(string) string { return "" }}, io.Discard); err == nil {
		t.Fatal("tampered chunk accepted")
	}
}

func TestLabelKitUsesKitPrompt(t *testing.T) {
	kit, m := makeKit(t, 12)
	pp := filepath.Join(kit, "prompt.md")
	os.Chmod(pp, 0o600)
	if err := os.WriteFile(pp, []byte("a different prompt"), 0o600); err != nil {
		t.Fatal(err)
	}
	fm := &fakeModel{replies: func(string) string { return "" }}
	if _, err := labelKit(kit, t.TempDir(), m, fm, io.Discard); err == nil || fm.calls != 0 {
		t.Fatalf("kit with mismatched prompt labeled (err %v, calls %d)", err, fm.calls)
	}
	// A kit built by an older binary keeps its own prompt: it is what gets sent.
	old := "older prompt\n"
	os.WriteFile(pp, []byte(old), 0o600)
	m.PromptSHA = sha([]byte(old))
	var sent string
	fm = &fakeModel{replies: func(string) string { return "" }, onSystem: func(s string) { sent = s }}
	labelKit(kit, t.TempDir(), m, fm, io.Discard)
	if sent != old {
		t.Fatalf("sent system prompt %q, want the kit's", sent)
	}
}

func TestCheckEndpoint(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:12434/v1", "http://localhost:8080", "http://[::1]:1/v1"} {
		if err := checkEndpoint(ok, false); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"https://api.example.com/v1", "http://192.0.2.10/v1", "ftp://127.0.0.1", "127.0.0.1:12434"} {
		if err := checkEndpoint(bad, false); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	if err := checkEndpoint("https://api.example.com/v1", true); err != nil {
		t.Error(err)
	}
	if err := checkEndpoint("http://api.example.com/v1", true); err == nil {
		t.Error("cleartext remote endpoint accepted with --allow-remote")
	}
}

func TestReadKey(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	os.WriteFile(p, []byte("# comment\n\n  sk-local  \n"), 0o600)
	if k, err := readKey(p); err != nil || k != "sk-local" {
		t.Fatalf("readKey = %q, %v", k, err)
	}
}

func TestReadKeyRejectsExposeOrReplaceableFiles(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "key")
	if err := os.WriteFile(p, []byte("sk-local\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(p); err == nil {
		t.Fatal("readKey accepted a group-readable key file")
	}
	if err := os.Chmod(p, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(p); err != nil {
		t.Fatalf("owner-only key file rejected: %v", err)
	}

	writable := filepath.Join(dir, "writable")
	if err := os.Mkdir(writable, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(writable, 0o777); err != nil {
		t.Fatal(err)
	}
	p = filepath.Join(writable, "key")
	if err := os.WriteFile(p, []byte("sk-local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey(p); err == nil {
		t.Fatal("readKey accepted a key in a world-writable directory")
	}
}

func TestCheckEndpointRejectsEmbeddedCredentials(t *testing.T) {
	for _, raw := range []string{
		"http://user:pass@127.0.0.1:12434/v1",
		"https://user:pass@api.example.com/v1",
	} {
		if err := checkEndpoint(raw, true); err == nil {
			t.Errorf("%s accepted embedded credentials", raw)
		}
	}
}

func TestLoadManifestRejectsUnsafeIdentifiers(t *testing.T) {
	kit, m := makeKit(t, 12)
	write := func() {
		t.Helper()
		b, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(kit, "manifest.json")
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	m.Chunks[0].File = "../chunk-001.txt"
	write()
	if _, err := loadManifest(kit); err == nil || !strings.Contains(err.Error(), "invalid chunk file") {
		t.Fatalf("manifest traversal chunk accepted: %v", err)
	}

	m.Chunks[0].File = "chunk-001.txt"
	m.Findings[0].ID = "F0001/../../x"
	write()
	if _, err := loadManifest(kit); err == nil || !strings.Contains(err.Error(), "invalid finding id") {
		t.Fatalf("manifest traversal finding id accepted: %v", err)
	}
}

func TestMarkdownCellEscapesHTMLAndPipes(t *testing.T) {
	got := cell(`<img src=x onerror=alert(1)> | pipe`)
	if !strings.Contains(got, "&lt;img src=x onerror=alert(1)&gt;") || !strings.Contains(got, `\| pipe`) {
		t.Fatalf("cell() = %q, want HTML escaped and pipe escaped", got)
	}
}

func fullLabels(m *Manifest, model string, pick func(FindingRef) string) *Labels {
	l := &Labels{Version: version, RunID: m.RunID, ReportSHA: m.ReportSHA, PromptSHA: m.PromptSHA, Model: model}
	for _, f := range m.Findings {
		l.Labels = append(l.Labels, Label{FindingRef: f, Label: pick(f), Reason: "r", Source: "model"})
	}
	return l
}

func TestAssembleReport(t *testing.T) {
	kit, m := makeKit(t, 12)
	l := fullLabels(m, "local-smol", func(f FindingRef) string {
		if f.Hint != "" {
			return "CLEAN"
		}
		return "CONFIRMED"
	})
	l.Labels = l.Labels[:3] // F0004 unlabeled
	b, _ := json.Marshal(l)
	lp := filepath.Join(kit, "labels-local-smol-s0.json")
	os.WriteFile(lp, b, 0o600)
	var out, errb bytes.Buffer
	if rc := dispatch([]string{"assemble", "--kit", kit}, func(string) string { return "" }, &out, &errb); rc != 1 {
		t.Fatalf("rc = %d (want 1 for an unlabeled finding): %s", rc, errb.String())
	}
	rb, err := os.ReadFile(filepath.Join(kit, "reviewer-report-local-smol-s0.md"))
	if err != nil {
		t.Fatal(err)
	}
	r := string(rb)
	for _, want := range []string{
		"<!-- audit-run-id: 20261206T120000Z -->\n# NightForge security review",
		"## Coverage matrix", "| `sys.firewall` | system | 0 | 0 | 1 |", "not run",
		"## Class exhaustion", "`sys.firewall` skipped on 1 target(s): needs root (1)",
		"## New since baseline", "| F0003 | medium | CONFIRMED | `repo.secrets` | app: internal/client/config.go |",
		"## Resolved since baseline", "Old key",
		"| F0001 | high | CONFIRMED | `sys.ssh-identity` | .ssh/id_ed25519 |",
		"## Unlabeled", "F0004 [low]",
		"Private key has no passphrase — ssh-keygen -p -f &lt;file&gt; (F0001)",
		"sudo nft list ruleset",
	} {
		if !strings.Contains(r, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	// Re-assembling after a re-label replaces the derived report.
	if rc := dispatch([]string{"assemble", "--kit", kit}, func(string) string { return "" }, io.Discard, io.Discard); rc != 1 {
		t.Fatalf("re-assemble rc = %d", rc)
	}
	// A label set from a different prompt is refused.
	l.PromptSHA = "other"
	b, _ = json.Marshal(l)
	os.WriteFile(filepath.Join(kit, "other.json"), b, 0o600)
	if rc := dispatch([]string{"assemble", "--kit", kit, "--labels", filepath.Join(kit, "other.json"), "--out", filepath.Join(kit, "x.md")}, func(string) string { return "" }, io.Discard, io.Discard); rc != 2 {
		t.Fatalf("mismatched label set rc = %d", rc)
	}
}

func TestScore(t *testing.T) {
	_, m := makeKit(t, 12)
	ref := fullLabels(m, "reference", func(f FindingRef) string {
		if f.Hint != "" {
			return "CLEAN"
		}
		return "CONFIRMED"
	})
	same := fullLabels(m, "same", func(f FindingRef) string {
		for _, x := range ref.Labels {
			if x.ID == f.ID {
				return x.Label
			}
		}
		return ""
	})
	if s := score(same, ref); s.Agree != 4 || s.Common != 4 || s.Kappa != 1 {
		t.Fatalf("identical sets: %+v", s)
	}
	all := fullLabels(m, "all", func(FindingRef) string { return "CONFIRMED" })
	s := score(all, ref)
	if s.Agree != 2 || s.Kappa != 0 || len(s.Disagree) != 0 {
		t.Fatalf("all-confirmed: agree %d kappa %v disagree %v", s.Agree, s.Kappa, s.Disagree)
	}
	flip := fullLabels(m, "flip", func(f FindingRef) string {
		if f.Severity == audit.SevHigh {
			return "CLEAN"
		}
		return "CONFIRMED"
	})
	if s := score(flip, ref); len(s.Disagree) != 1 || !strings.Contains(s.Disagree[0], "reference CONFIRMED, got CLEAN") {
		t.Fatalf("high disagreement not listed: %v", s.Disagree)
	}
	var w bytes.Buffer
	writeScore(&w, all, ref, s)
	if !strings.Contains(w.String(), "Agreement: 2/4 (50.0%)") {
		t.Fatal(w.String())
	}
}

func TestScoreDuplicatesAndUnanswered(t *testing.T) {
	f := FindingRef{ID: "F0001", Check: "repo.remotes", Target: "/p/app", Severity: audit.SevHigh, Title: "Credential in remote URL", Location: "origin"}
	g := f
	g.ID = "F0002"
	mk := func(a, b, srcB string) *Labels {
		return &Labels{Labels: []Label{{FindingRef: f, Label: a, Source: "model"}, {FindingRef: g, Label: b, Source: srcB}}}
	}
	ref := mk("CONFIRMED", "CLEAN", "model")
	if s := score(mk("CONFIRMED", "CLEAN", "model"), ref); s.Agree != 2 || s.Common != 2 {
		t.Fatalf("duplicate keys mispaired: %+v", s)
	}
	refMissing := mk("CONFIRMED", "UNVERIFIED", "missing")
	if s := score(mk("CONFIRMED", "UNVERIFIED", "missing"), refMissing); s.Common != 1 || s.Agree != 1 || s.Unanswered != 1 {
		t.Fatalf("fallback labels counted as agreement: %+v", s)
	}
}

func TestWriteReplaceRefusesSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	os.WriteFile(target, []byte("keep"), 0o600)
	link := filepath.Join(dir, "labels.json")
	os.Symlink(target, link)
	if err := writeReplace(link, []byte("x")); err == nil {
		t.Fatal("wrote through a symlink")
	}
	if b, _ := os.ReadFile(target); string(b) != "keep" {
		t.Fatal("symlink target changed")
	}
	p := filepath.Join(dir, "out.md")
	if err := writeReplace(p, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if err := writeReplace(p, []byte("b")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "b" {
		t.Fatal("not replaced")
	}
}

func TestClientRefusesRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/v1/chat/completions", http.StatusTemporaryRedirect)
	}))
	defer srv.Close()
	c := newClient(srv.URL, "", "m", 0, 16, time.Second)
	if _, err := c.complete("s", "u"); err == nil || !strings.Contains(err.Error(), "redirect") {
		t.Fatalf("redirect followed or wrong error: %v", err)
	}
}

func TestClientSendsPinnedSampling(t *testing.T) {
	var got map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"choices":[{"message":{"content":"F0001 | CLEAN | x"}}]}`))
	}))
	defer srv.Close()
	reply, err := newClient(srv.URL+"/", "k", "local-smol", 7, 64, time.Second).complete("s", "u")
	if err != nil || reply != "F0001 | CLEAN | x" {
		t.Fatalf("reply %q err %v", reply, err)
	}
	if got["temperature"].(float64) != 0 || got["seed"].(float64) != 7 || got["model"] != "local-smol" || auth != "Bearer k" {
		t.Fatalf("request = %v auth %q", got, auth)
	}
}
