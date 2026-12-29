package themeadapter

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Source: NIGH-16 goal and NIGH-9 approved plan part A4 (media-creative-adapters).
func TestMediaAdaptersApplyFilterAndSkipAbsent(t *testing.T) {
	srcRoot := filepath.Join("..", "..", "dotfiles", "theme-adapters", ".config", "nightforge", "theme-adapters")
	apps := []string{"cava", "imv", "mpv", "satty"}

	regDir := t.TempDir()
	for _, app := range apps {
		copyDir(t, filepath.Join(srcRoot, app), filepath.Join(regDir, app))
	}

	colorsFile := filepath.Join(t.TempDir(), "colors.toml")
	colorsTOML := strings.Join([]string{
		`mode = "dark"`,
		`accent = "#e0a83c"`,
		`background = "#2c2525"`,
		`foreground = "#e6d9db"`,
		"",
	}, "\n")
	if err := os.WriteFile(colorsFile, []byte(colorsTOML), 0o644); err != nil {
		t.Fatalf("write colors.toml: %v", err)
	}

	// Absent app config dirs must skip without creating directories.
	emptyHome := t.TempDir()
	emptyState := filepath.Join(t.TempDir(), "state.json")
	skipRep, err := Run(context.Background(), Options{
		RegistryDir: regDir,
		StateFile:   emptyState,
		HomeDir:     emptyHome,
		ThemeName:   "gilded",
		ColorCmd:    "",
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"cava": true, "satty": true, "mpv": true, "imv": true},
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("absent-dir dry-run failed: %v", err)
	}
	if len(skipRep.Actions) != 4 {
		t.Fatalf("want 4 skip actions, got %d: %+v", len(skipRep.Actions), skipRep.Actions)
	}
	for _, a := range skipRep.Actions {
		if a.Status != StatusSkip || !strings.Contains(a.Reason, "app config dir absent") {
			t.Errorf("adapter %s: want skip for absent dir, got %+v", a.Adapter, a)
		}
	}
	entries, err := os.ReadDir(emptyHome)
	if err != nil {
		t.Fatalf("read empty home: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected empty home to stay untouched, found %v", entries)
	}

	// Present app config dirs with existing unmanaged user files that must stay untouched.
	home := t.TempDir()
	appDirs := []string{
		filepath.Join(home, ".config", "cava", "themes"),
		filepath.Join(home, ".config", "satty"),
		filepath.Join(home, ".config", "mpv"),
		filepath.Join(home, ".config", "imv"),
	}
	for _, dir := range appDirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	existingUserFiles := map[string]string{
		filepath.Join(home, ".config", "cava", "themes", "solarized_dark"): "[color]\nbackground = '#001e26'\n",
		filepath.Join(home, ".config", "satty", "overrides.css"):           ".toolbar { background-color: #0D0F1A; }\n",
		filepath.Join(home, ".config", "imv", "config"):                    "[binds]\n<Ctrl+x> = quit\n",
	}
	for path, content := range existingUserFiles {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write existing %s: %v", path, err)
		}
	}

	stateFile := filepath.Join(t.TempDir(), "state.json")

	// --only with --skip must include only the remaining selected adapters.
	filteredRep, err := Run(context.Background(), Options{
		RegistryDir: regDir,
		StateFile:   stateFile,
		HomeDir:     home,
		ThemeName:   "gilded",
		ColorCmd:    "",
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"cava": true, "satty": true, "mpv": true, "imv": true},
		Skip:        map[string]bool{"mpv": true, "imv": true},
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("filtered dry-run failed: %v", err)
	}
	gotFiltered := make([]string, 0, len(filteredRep.Actions))
	for _, a := range filteredRep.Actions {
		gotFiltered = append(gotFiltered, a.Adapter)
		if a.Status != StatusCreate {
			t.Errorf("filtered adapter %s: want create, got %+v", a.Adapter, a)
		}
	}
	if !reflect.DeepEqual(gotFiltered, []string{"cava", "satty"}) {
		t.Fatalf("filtered adapters = %v, want [cava satty]", gotFiltered)
	}

	// Real apply without --theme writes all 4 files atomically with no unresolved
	// placeholders (including {theme_name}) and leaves existing user files untouched.
	applyRep, err := Run(context.Background(), Options{
		RegistryDir: regDir,
		StateFile:   stateFile,
		HomeDir:     home,
		ThemeName:   "",
		ColorCmd:    "",
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"cava": true, "satty": true, "mpv": true, "imv": true},
		NoPostApply: true,
	})
	if err != nil {
		t.Fatalf("apply failed: %v", err)
	}
	if applyRep.HasErrors() {
		t.Fatalf("apply returned errors: %+v", applyRep.Actions)
	}

	wantSubstrings := map[string][]string{
		filepath.Join(home, ".config", "cava", "themes", "omarchy"): {
			"background = '#2c2525'",
			"foreground = '#e6d9db'",
			"gradient_color_1 = '#e0a83c'",
		},
		filepath.Join(home, ".config", "satty", "omarchy.css"): {
			"background-color: #2c2525;",
			"color: #e6d9db;",
			"border-bottom: 1px solid #e0a83c;",
		},
		filepath.Join(home, ".config", "mpv", "omarchy.conf"): {
			"background-color='#2c2525'",
			"osd-color='#e6d9db'",
			"osd-border-color='#e0a83c'",
		},
		filepath.Join(home, ".config", "imv", "omarchy.conf"): {
			"background = 2c2525",
			"overlay_background_color = 2c2525",
			"overlay_text_color = e6d9db",
			"accent=#e0a83c",
		},
	}
	for path, wants := range wantSubstrings {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read rendered %s: %v", path, err)
		}
		text := string(raw)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %q; got:\n%s", path, want, text)
			}
		}
		for _, unresolved := range []string{"{background}", "{foreground}", "{accent}", "{background.strip}", "{foreground.strip}", "{theme_name}"} {
			if strings.Contains(text, unresolved) {
				t.Errorf("%s still contains unresolved placeholder %s", path, unresolved)
			}
		}
	}

	for path, want := range existingUserFiles {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read existing %s: %v", path, err)
		}
		if string(got) != want {
			t.Errorf("existing user file %s was modified: got %q, want %q", path, string(got), want)
		}
	}

	for _, dir := range appDirs {
		dirEntries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("readdir %s: %v", dir, err)
		}
		for _, e := range dirEntries {
			if strings.HasPrefix(e.Name(), ".theme-adapter-") && strings.HasSuffix(e.Name(), ".tmp") {
				t.Errorf("leftover temp file in %s: %s", dir, e.Name())
			}
		}
	}

	// Second apply is idempotent.
	rerunRep, err := Run(context.Background(), Options{
		RegistryDir: regDir,
		StateFile:   stateFile,
		HomeDir:     home,
		ThemeName:   "",
		ColorCmd:    "",
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"cava": true, "satty": true, "mpv": true, "imv": true},
		NoPostApply: true,
	})
	if err != nil {
		t.Fatalf("rerun failed: %v", err)
	}
	for _, a := range rerunRep.Actions {
		if a.Status != StatusUnchanged {
			t.Errorf("rerun adapter %s: want unchanged, got %+v", a.Adapter, a)
		}
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dst, err)
	}
	if err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	}); err != nil {
		t.Fatalf("copyDir %s -> %s: %v", src, dst, err)
	}
}
