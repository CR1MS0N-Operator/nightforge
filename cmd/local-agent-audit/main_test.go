package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditArgs(t *testing.T) {
	got := auditArgs("/out", "/repos", "none", "/out/latest.json", true, "/out/provenance.pending.json")
	want := []string{"--out", "/out", "--fail-on", "none", "--provenance", "/out/provenance.pending.json", "--repos-under", "/repos", "--baseline", "/out/latest.json"}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("auditArgs = %q, want %q", got, want)
	}
}

func TestRunInvokesAuditctl(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(out, "latest.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	argsFile := filepath.Join(tmp, "args")
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo auditctl 0.0.0-test; exit 0; fi\nprintf '%s\\n' \"$@\" > " + argsFile + "\nout=\"$2\"; shift 2; while [ $# -gt 0 ]; do case \"$1\" in --out) out=\"$2\";; esac; shift; done; printf '{\"results\":[]}' > \"$out/latest.json\"\n"
	if err := os.WriteFile(filepath.Join(bin, "auditctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	getenv := func(key string) string {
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
	var stdout, stderr strings.Builder
	if code := run(getenv, &stdout, &stderr, func() int { return 1000 }); code != 0 {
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
	provPath := got[provIdx+1]
	wantTail := []string{"--out", out, "--fail-on", "none", "--provenance", provPath, "--repos-under", projects, "--baseline", filepath.Join(out, "latest.json")}
	if strings.Join(got, "\x00") != strings.Join(wantTail, "\x00") {
		t.Errorf("auditctl args = %q, want %q", got, wantTail)
	}
	provBytes, err := os.ReadFile(filepath.Join(out, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(provBytes), `"kind": "auditctl"`) && !strings.Contains(string(provBytes), `"kind":"auditctl"`) {
		t.Errorf("provenance.json lacks default kind: %q", provBytes)
	}
	if _, err := os.Stat(filepath.Join(out, "provenance.pending.json")); !os.IsNotExist(err) {
		t.Error("provenance.pending.json was not cleaned up")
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
	p := buildProvenance(getenv, "", "", "", prompt, "", "")
	if p.Kind != "auditctl" {
		t.Errorf("kind = %q", p.Kind)
	}
	if p.Model != "lfm2.5-7b" || p.ModelSeed != "42" {
		t.Errorf("model = %q seed = %q", p.Model, p.ModelSeed)
	}
	if p.PromptSHA == "" || p.PromptFile != prompt {
		t.Errorf("prompt not pinned: sha=%q file=%q", p.PromptSHA, p.PromptFile)
	}
}
