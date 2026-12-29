package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CR1MS0N-Operator/nightforge/internal/themeadapter"
)

// Intent: CLI flags drive dry-run JSON output, real apply, and exit codes
// without hardcoding an app list.
func TestCLIDryRunAndApply(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	reg := filepath.Join(root, "registry")
	state := filepath.Join(root, "state.json")
	appDir := filepath.Join(home, ".config", "sample-app")
	adapterDir := filepath.Join(reg, "sample-app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(adapterDir, 0o755); err != nil {
		t.Fatal(err)
	}

	colorsFile := filepath.Join(root, "colors.toml")
	if err := os.WriteFile(colorsFile, []byte("background = \"#121519\"\naccent = \"#5294a3\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := `{"enabled":true,"template":"t.conf","destination":"~/.config/sample-app/theme.conf"}`
	if err := os.WriteFile(filepath.Join(adapterDir, "config.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(adapterDir, "t.conf"), []byte("bg={background}\naccent={accent.strip}\ntheme={theme_name}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	code := run([]string{
		"--registry", reg,
		"--state", state,
		"--home", home,
		"--color-cmd", "",
		"--colors-file", colorsFile,
		"--dry-run",
		"--format", "json",
		"sumi",
	}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("dry-run exit=%d stderr=%s", code, errBuf.String())
	}
	var rep themeadapter.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("invalid json: %v\n%s", err, out.String())
	}
	if !rep.DryRun || len(rep.Actions) != 1 || rep.Actions[0].Status != themeadapter.StatusCreate {
		t.Fatalf("unexpected dry-run report: %+v", rep)
	}

	dest := filepath.Join(appDir, "theme.conf")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("dry-run wrote %s", dest)
	}

	out.Reset()
	errBuf.Reset()
	code = run([]string{
		"--registry", reg,
		"--state", state,
		"--home", home,
		"--color-cmd", "",
		"--colors-file", colorsFile,
		"sumi",
	}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("apply exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "create") || !strings.Contains(out.String(), "sample-app") {
		t.Fatalf("unexpected text output: %q", out.String())
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "bg=#121519\naccent=5294a3\ntheme=sumi\n" {
		t.Fatalf("unexpected destination content: %q", string(got))
	}
}

func TestCLIUsageErrors(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"--format", "yaml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 for bad format, got %d", code)
	}
}
