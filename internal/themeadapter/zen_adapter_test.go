package themeadapter

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Intent: NIGH-17 opt-in Zen Browser chrome/userChrome.css adapter contract.
// Verifies the checked-in folder stays opt-in (disabled), renders valid CSS
// with real palette colors when enabled against a profile chrome dir, leaves
// zen-themes.css untouched, skips absent profile dirs, refuses to overwrite
// unmanaged userChrome.css, updates atomically on theme change, and removes
// only the managed file when disabled.
func TestZenAdapter(t *testing.T) {
	shippedReg := filepath.Join("..", "..", "dotfiles", "theme-adapters", ".config", "nightforge", "theme-adapters")
	shippedZen := filepath.Join(shippedReg, "zen")

	cfgBytes, err := os.ReadFile(filepath.Join(shippedZen, "config.json"))
	if err != nil {
		t.Fatalf("read shipped config.json: %v", err)
	}
	tplBytes, err := os.ReadFile(filepath.Join(shippedZen, "userChrome.css.tpl"))
	if err != nil {
		t.Fatalf("read shipped userChrome.css.tpl: %v", err)
	}

	// Verify shipped folder is valid and opt-in disabled.
	stateDisabled := filepath.Join(t.TempDir(), "state.json")
	rep, err := Run(context.Background(), Options{
		RegistryDir: shippedReg,
		StateFile:   stateDisabled,
		HomeDir:     t.TempDir(),
		Only:        map[string]bool{"zen": true},
		DryRun:      true,
		ColorCmd:    "",
		ColorsFile:  filepath.Join(t.TempDir(), "unused.toml"),
	})
	if err != nil {
		t.Fatalf("shipped dry-run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Adapter != "zen" || rep.Actions[0].Status != StatusSkip || rep.Actions[0].Reason != "disabled" {
		t.Fatalf("expected shipped zen adapter to skip as disabled, got %+v", rep.Actions)
	}

	root := t.TempDir()
	home := filepath.Join(root, "home")
	reg := filepath.Join(root, "registry")
	zenDir := filepath.Join(reg, "zen")
	state := filepath.Join(root, "state.json")
	if err := os.MkdirAll(zenDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Real palette snapshots from Omarchy haven (light) and gilded (dark).
	havenPath := filepath.Join(root, "haven.toml")
	havenTOML := strings.Join([]string{
		`mode = "light"`,
		`accent = "#795334"`,
		`selection = "#CEDBD5"`,
		`muted = "#526056"`,
		`background = "#EEE8DA"`,
		`dark_background = "#E7DFD0"`,
		`lighter_background = "#E2DAC9"`,
		`foreground = "#263D40"`,
		"",
	}, "\n")
	if err := os.WriteFile(havenPath, []byte(havenTOML), 0o644); err != nil {
		t.Fatal(err)
	}
	gildedPath := filepath.Join(root, "gilded.toml")
	gildedTOML := strings.Join([]string{
		`mode = "dark"`,
		`accent = "#e0a83c"`,
		`selection = "#403e41"`,
		`muted = "#72696a"`,
		`background = "#2c2525"`,
		`dark_background = "#211b1b"`,
		`lighter_background = "#3d2f2a"`,
		`foreground = "#e6d9db"`,
		"",
	}, "\n")
	if err := os.WriteFile(gildedPath, []byte(gildedTOML), 0o644); err != nil {
		t.Fatal(err)
	}

	var cfg Config
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatalf("parse shipped config.json: %v", err)
	}
	enabled := true
	cfg.Enabled = &enabled
	cfg.Destination = "~/.config/zen/test-profile/chrome/userChrome.css"
	cfg.AppConfigDir = "~/.config/zen/test-profile/chrome"
	writeCfg := func(c Config) {
		t.Helper()
		b, err := json.MarshalIndent(c, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(zenDir, "config.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeCfg(cfg)
	if err := os.WriteFile(filepath.Join(zenDir, "userChrome.css.tpl"), tplBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	chromeDir := filepath.Join(home, ".config", "zen", "test-profile", "chrome")
	dest := filepath.Join(chromeDir, "userChrome.css")

	// Absent chrome/ dir must be skipped without creating it.
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "haven",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  havenPath,
	})
	if err != nil {
		t.Fatalf("absent-dir run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusSkip {
		t.Fatalf("expected skip for absent chrome dir, got %+v", rep.Actions)
	}
	if _, err := os.Stat(chromeDir); !os.IsNotExist(err) {
		t.Fatalf("expected absent chrome dir not to be created")
	}

	// Create chrome dir with existing zen-themes.css and unmanaged userChrome.css.
	if err := os.MkdirAll(chromeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	zenMods := "/* Zen Mods fixture */\n"
	zenModsPath := filepath.Join(chromeDir, "zen-themes.css")
	if err := os.WriteFile(zenModsPath, []byte(zenMods), 0o644); err != nil {
		t.Fatal(err)
	}
	unmanaged := "/* user owned */\n"
	if err := os.WriteFile(dest, []byte(unmanaged), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "haven",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  havenPath,
	})
	if err != nil {
		t.Fatalf("unmanaged-dest run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusRefuse {
		t.Fatalf("expected refuse for unmanaged userChrome.css, got %+v", rep.Actions)
	}
	if got, err := os.ReadFile(dest); err != nil || string(got) != unmanaged {
		t.Fatalf("unmanaged userChrome.css was modified: %q err=%v", string(got), err)
	}

	// Remove unmanaged file and test create, unchanged, update, disable/remove.
	if err := os.Remove(dest); err != nil {
		t.Fatal(err)
	}

	unresolvedRe := regexp.MustCompile(`\{[a-z0-9_]+(\.strip)?\}`)
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "haven",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  havenPath,
	})
	if err != nil {
		t.Fatalf("create run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusCreate {
		t.Fatalf("expected create, got %+v", rep.Actions)
	}
	gotHaven, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	rendered := string(gotHaven)
	if unresolvedRe.MatchString(rendered) {
		t.Fatalf("unresolved placeholder left in rendered CSS: %s", unresolvedRe.FindString(rendered))
	}
	if !strings.Contains(rendered, "--zen-primary-color: #795334 !important;") {
		t.Fatalf("missing haven accent in rendered CSS:\n%s", rendered)
	}
	if !strings.Contains(rendered, "--zen-main-browser-background: #EEE8DA !important;") {
		t.Fatalf("missing haven background in rendered CSS:\n%s", rendered)
	}
	if strings.Count(rendered, "{") != strings.Count(rendered, "}") {
		t.Fatalf("unbalanced CSS braces in rendered CSS")
	}

	// Idempotent rerun stays unchanged.
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "haven",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  havenPath,
	})
	if err != nil {
		t.Fatalf("rerun failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusUnchanged {
		t.Fatalf("expected unchanged on rerun, got %+v", rep.Actions)
	}

	// Theme switch updates atomically to gilded colors.
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "gilded",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  gildedPath,
	})
	if err != nil {
		t.Fatalf("update run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusUpdate {
		t.Fatalf("expected update on theme change, got %+v", rep.Actions)
	}
	gotGilded, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotGilded), "--zen-primary-color: #e0a83c !important;") {
		t.Fatalf("missing gilded accent in rendered CSS:\n%s", string(gotGilded))
	}
	if gotMods, err := os.ReadFile(zenModsPath); err != nil || string(gotMods) != zenMods {
		t.Fatalf("zen-themes.css was modified: %q err=%v", string(gotMods), err)
	}

	// Disabling removes only the managed userChrome.css and keeps zen-themes.css.
	disabled := false
	cfg.Enabled = &disabled
	writeCfg(cfg)
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "gilded",
		Only:        map[string]bool{"zen": true},
		ColorCmd:    "",
		ColorsFile:  gildedPath,
	})
	if err != nil {
		t.Fatalf("disable run failed: %v", err)
	}
	if len(rep.Actions) != 1 || rep.Actions[0].Status != StatusRemove {
		t.Fatalf("expected remove when disabled, got %+v", rep.Actions)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("expected managed userChrome.css removed on disable")
	}
	if gotMods, err := os.ReadFile(zenModsPath); err != nil || string(gotMods) != zenMods {
		t.Fatalf("zen-themes.css was modified after disable: %q err=%v", string(gotMods), err)
	}
}
