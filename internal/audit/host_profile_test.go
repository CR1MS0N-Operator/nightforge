package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEvaluateHostProfileMatchesAndDetectsDrift(t *testing.T) {
	procSys := t.TempDir()
	home := t.TempDir()
	profileDir := t.TempDir()

	writeFile := func(base, rel, body string) {
		t.Helper()
		p := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	profileJSON := `{
  "schema_version": "v1",
  "profile": "test-profile",
  "sysctl_expected": {
    "vm.swappiness": "10",
    "kernel.kptr_restrict": "2"
  },
  "sysctl_non_breakage": {
    "kernel.yama.ptrace_scope": "1"
  },
  "user_dropins": [
    {
      "rel_path": ".config/uwsm/env.d/90-shell-rhi-glyph.conf",
      "purpose": "Quickshell Vulkan RHI",
      "required_tokens": ["QSG_RHI_BACKEND=vulkan"]
    }
  ]
}`
	profilePath := filepath.Join(profileDir, "profile.json")
	if err := os.WriteFile(profilePath, []byte(profileJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	// Clean case: zero findings
	writeFile(procSys, "vm/swappiness", "10\n")
	writeFile(procSys, "kernel/kptr_restrict", "2\n")
	writeFile(procSys, "kernel/yama/ptrace_scope", "1\n")
	writeFile(home, ".config/uwsm/env.d/90-shell-rhi-glyph.conf", "QSG_RHI_BACKEND=vulkan\n")

	cleanRes := &Result{ID: "sys.host-profile"}
	evaluateHostProfile(profilePath, procSys, home, cleanRes)
	if len(cleanRes.Findings) != 0 {
		t.Fatalf("expected 0 findings on clean profile, got %#v", cleanRes.Findings)
	}

	// Drift case: hardening drift + non-breakage drift + missing user drop-in
	writeFile(procSys, "kernel/kptr_restrict", "1\n")
	writeFile(procSys, "kernel/yama/ptrace_scope", "2\n")
	_ = os.Remove(filepath.Join(home, ".config/uwsm/env.d/90-shell-rhi-glyph.conf"))

	driftRes := &Result{ID: "sys.host-profile"}
	evaluateHostProfile(profilePath, procSys, home, driftRes)
	if len(driftRes.Findings) != 3 {
		t.Fatalf("expected 3 findings on drifted profile, got %d: %#v", len(driftRes.Findings), driftRes.Findings)
	}
	var titles []string
	for _, f := range driftRes.Findings {
		titles = append(titles, f.Title)
	}
	joined := strings.Join(titles, " | ")
	for _, want := range []string{"kernel.kptr_restrict", "kernel.yama.ptrace_scope", "user drop-in missing"} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected finding matching %q in %q", want, joined)
		}
	}
}

func TestRepoHostProfileJSONIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "system", "profile.json")
	res := &Result{ID: "sys.host-profile"}
	evaluateHostProfile(path, t.TempDir(), t.TempDir(), res)
	for _, f := range res.Findings {
		if strings.Contains(f.Title, "Malformed") || strings.Contains(f.Title, "Unable to read") {
			t.Fatalf("repo system/profile.json failed parse: %#v", f)
		}
	}
}
