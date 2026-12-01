package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditArgs(t *testing.T) {
	got := auditArgs("/out", "/repos", "none", "/out/latest.json", true)
	want := []string{"--out", "/out", "--fail-on", "none", "--repos-under", "/repos", "--baseline", "/out/latest.json"}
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
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n"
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
	want := []string{"--out", out, "--fail-on", "none", "--repos-under", projects, "--baseline", filepath.Join(out, "latest.json")}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("auditctl args = %q, want %q", got, want)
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
