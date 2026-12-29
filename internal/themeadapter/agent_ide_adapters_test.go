package themeadapter

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func repoAdaptersDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "..", "dotfiles", "omarchy-user", ".config", "nightforge", "theme-adapters"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("missing repo adapters dir %s: %v", dir, err)
	}
	return dir
}

func requireJQ(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq not installed")
	}
}

func writeColorsFile(t *testing.T, dir, mode, bg, fg, accent string) string {
	t.Helper()
	p := filepath.Join(dir, "colors.toml")
	content := strings.Join([]string{
		`mode = "` + mode + `"`,
		`background = "` + bg + `"`,
		`foreground = "` + fg + `"`,
		`accent = "` + accent + `"`,
		`darker_background = "` + bg + `"`,
		`lighter_background = "` + bg + `"`,
		`selection_background = "#334455"`,
		`selection_foreground = "` + fg + `"`,
		`cursor = "` + fg + `"`,
	}, "\n") + "\n"
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Intent: antigravity and devin opt-in folders honor --only/--skip selection,
// emit exact sidecar paths in dry-run, write nothing when dry-run is set, and
// leave no literal {theme_name} placeholder when ThemeName is omitted.
func TestAgentIDEAdaptersDryRunAndSelection(t *testing.T) {
	reg := repoAdaptersDir(t)
	root := t.TempDir()
	home := filepath.Join(root, "home")
	state := filepath.Join(root, "state.json")
	colorsFile := writeColorsFile(t, root, "dark", "#121519", "#E6ECF2", "#5294A3")

	for _, dir := range []string{
		filepath.Join(home, ".config", "Antigravity"),
		filepath.Join(home, ".config", "Devin"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	rep, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"antigravity": true, "devin": true},
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if rep.HasErrors() {
		t.Fatalf("unexpected dry-run errors: %+v", rep.Actions)
	}
	if len(rep.Actions) != 2 {
		t.Fatalf("expected 2 actions, got %d: %+v", len(rep.Actions), rep.Actions)
	}
	wantPaths := map[string]string{
		"antigravity": filepath.Join(home, ".config", "Antigravity", "omarchy-theme.json"),
		"devin":       filepath.Join(home, ".config", "Devin", "omarchy-theme.json"),
	}
	for _, a := range rep.Actions {
		want, ok := wantPaths[a.Adapter]
		if !ok {
			t.Fatalf("unexpected adapter %q", a.Adapter)
		}
		if a.Status != StatusCreate || a.Path != want || !a.PostApply {
			t.Fatalf("unexpected action for %s: %+v", a.Adapter, a)
		}
		if _, err := os.Stat(a.Path); !os.IsNotExist(err) {
			t.Fatalf("dry-run created %s", a.Path)
		}
	}

	repSkip, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"antigravity": true, "devin": true},
		Skip:        map[string]bool{"antigravity": true},
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("skip dry-run failed: %v", err)
	}
	if len(repSkip.Actions) != 1 || repSkip.Actions[0].Adapter != "devin" {
		t.Fatalf("expected only devin after skip, got %+v", repSkip.Actions)
	}

	repNone, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsFile,
		Only:        map[string]bool{"nonexistent": true},
		DryRun:      true,
	})
	if err != nil {
		t.Fatalf("nonexistent dry-run failed: %v", err)
	}
	if len(repNone.Actions) != 0 {
		t.Fatalf("expected 0 actions for nonexistent selector, got %+v", repNone.Actions)
	}
}

// Intent: {theme_name} defaults to empty string when --theme is omitted so
// templates never emit a literal "{theme_name}" placeholder.
func TestThemeNameDefaultsEmptyWhenOmitted(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	reg := filepath.Join(root, "reg")
	state := filepath.Join(root, "state.json")
	appDir := filepath.Join(home, ".config", "demo")
	adapterDir := filepath.Join(reg, "demo")
	for _, dir := range []string{appDir, adapterDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	colorsFile := writeColorsFile(t, root, "dark", "#121519", "#E6ECF2", "#5294A3")
	if err := os.WriteFile(filepath.Join(adapterDir, "config.json"), []byte(`{"enabled":true,"template":"t.json","destination":"~/.config/demo/t.json"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(adapterDir, "t.json"), []byte(`{"theme":"{theme_name}","bg":"{background}"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsFile,
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("apply failed: err=%v actions=%+v", err, rep.Actions)
	}
	got, err := os.ReadFile(filepath.Join(appDir, "t.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"theme":"","bg":"#121519"}` {
		t.Fatalf("expected empty theme_name, got %q", got)
	}
}

// Intent: antigravity adapter writes an owned sidecar (with no literal
// {theme_name}) and safely merges only theme keys into ~/.gemini/config/config.json
// (0600) and app_storage.json (0644), preserving unrelated fields and refusing
// malformed targets.
func TestAgentIDEAdaptersAntigravityApplyAndAdverse(t *testing.T) {
	requireJQ(t)
	reg := repoAdaptersDir(t)
	root := t.TempDir()
	home := filepath.Join(root, "home")
	state := filepath.Join(root, "state.json")
	t.Setenv("HOME", home)

	agDir := filepath.Join(home, ".config", "Antigravity")
	geminiDir := filepath.Join(home, ".gemini", "config")
	if err := os.MkdirAll(agDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(geminiDir, 0o700); err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(geminiDir, "config.json")
	initialCfg := `{
  "plugins": {"keep": true},
  "sidecars": ["existing"],
  "userSettings": {
    "permissionPreset": "strict",
    "themeMode": "THEME_MODE_DARK",
    "customThemeSeedsDark": {
      "background": "#101010",
      "foregroundOverride": "#FFFFFF",
      "primary": "#FFC799"
    }
  }
}`
	if err := os.WriteFile(cfgPath, []byte(initialCfg), 0o600); err != nil {
		t.Fatal(err)
	}
	storagePath := filepath.Join(agDir, "app_storage.json")
	initialStorage := `{
  "zoomLevel": 1,
  "hubSurfaceBackgroundColor": "#101010"
}`
	if err := os.WriteFile(storagePath, []byte(initialStorage), 0o644); err != nil {
		t.Fatal(err)
	}

	// Dark apply without ThemeName.
	darkColors := writeColorsFile(t, root, "dark", "#14181C", "#E8EEF2", "#5294A3")
	rep, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  darkColors,
		Only:        map[string]bool{"antigravity": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("dark apply failed: err=%v actions=%+v", err, rep.Actions)
	}

	sidecar := filepath.Join(agDir, "omarchy-theme.json")
	sidecarBytes, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sidecarBytes), "{theme_name}") {
		t.Fatalf("sidecar kept literal {theme_name}: %s", sidecarBytes)
	}
	var sc map[string]string
	if err := json.Unmarshal(sidecarBytes, &sc); err != nil {
		t.Fatalf("invalid sidecar JSON: %v\n%s", err, sidecarBytes)
	}
	if sc["background"] != "#14181C" || sc["foreground"] != "#E8EEF2" || sc["accent"] != "#5294A3" {
		t.Fatalf("unexpected sidecar values: %+v", sc)
	}

	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("config.json perm changed: got %o want 600", info.Mode().Perm())
	}
	var cfg map[string]any
	cfgBytes, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatalf("corrupt config.json: %v\n%s", err, cfgBytes)
	}
	us := cfg["userSettings"].(map[string]any)
	if us["permissionPreset"] != "strict" || us["themeMode"] != "THEME_MODE_DARK" {
		t.Fatalf("unexpected userSettings: %+v", us)
	}
	darkSeeds := us["customThemeSeedsDark"].(map[string]any)
	if darkSeeds["background"] != "#14181C" || darkSeeds["foregroundOverride"] != "#E8EEF2" || darkSeeds["primary"] != "#5294A3" {
		t.Fatalf("unexpected dark seeds: %+v", darkSeeds)
	}
	if cfg["plugins"].(map[string]any)["keep"] != true {
		t.Fatalf("plugins key lost: %+v", cfg["plugins"])
	}

	storageInfo, err := os.Stat(storagePath)
	if err != nil {
		t.Fatal(err)
	}
	if storageInfo.Mode().Perm() != 0o644 {
		t.Fatalf("app_storage.json perm changed: got %o want 644", storageInfo.Mode().Perm())
	}
	var st map[string]any
	stBytes, err := os.ReadFile(storagePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(stBytes, &st); err != nil {
		t.Fatal(err)
	}
	if st["hubSurfaceBackgroundColor"] != "#14181C" || st["zoomLevel"].(float64) != 1 {
		t.Fatalf("unexpected app_storage.json: %+v", st)
	}

	// Light apply preserves dark seeds and switches themeMode.
	lightColors := writeColorsFile(t, root, "light", "#EEE8DA", "#263D40", "#795334")
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "haven",
		ColorsFile:  lightColors,
		Only:        map[string]bool{"antigravity": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("light apply failed: err=%v actions=%+v", err, rep.Actions)
	}
	cfgBytes, err = os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg = nil
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		t.Fatal(err)
	}
	us = cfg["userSettings"].(map[string]any)
	if us["themeMode"] != "THEME_MODE_LIGHT" {
		t.Fatalf("expected THEME_MODE_LIGHT, got %v", us["themeMode"])
	}
	lightSeeds := us["customThemeSeedsLight"].(map[string]any)
	if lightSeeds["background"] != "#EEE8DA" || lightSeeds["primary"] != "#795334" {
		t.Fatalf("unexpected light seeds: %+v", lightSeeds)
	}
	if us["customThemeSeedsDark"].(map[string]any)["background"] != "#14181C" {
		t.Fatalf("dark seeds clobbered on light switch: %+v", us["customThemeSeedsDark"])
	}

	// Adverse: malformed config.json fails without corrupting the file or app_storage.json.
	badCfg := []byte("{not valid json")
	if err := os.WriteFile(cfgPath, badCfg, 0o600); err != nil {
		t.Fatal(err)
	}
	nextColors := writeColorsFile(t, root, "dark", "#0A0B0C", "#FAFAFA", "#00AAFF")
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "badtest",
		ColorsFile:  nextColors,
		Only:        map[string]bool{"antigravity": true},
	})
	if err != nil {
		t.Fatalf("unexpected runner error: %v", err)
	}
	if !rep.HasErrors() {
		t.Fatalf("expected post-apply error on malformed config.json, got %+v", rep.Actions)
	}
	gotBad, _ := os.ReadFile(cfgPath)
	if string(gotBad) != string(badCfg) {
		t.Fatalf("malformed config.json was altered: %q", gotBad)
	}
	stAfterBad, _ := os.ReadFile(storagePath)
	var stAfter map[string]any
	if err := json.Unmarshal(stAfterBad, &stAfter); err != nil {
		t.Fatal(err)
	}
	if stAfter["hubSurfaceBackgroundColor"] != "#EEE8DA" {
		t.Fatalf("app_storage.json mutated despite invalid config.json: %+v", stAfter)
	}

	// Absent config.json retries pending post-apply with unchanged colors.toml
	// and skips creating a stray config.json.
	if err := os.Remove(cfgPath); err != nil {
		t.Fatal(err)
	}
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "badtest",
		ColorsFile:  nextColors,
		Only:        map[string]bool{"antigravity": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("expected pending retry to succeed with absent config.json: err=%v actions=%+v", err, rep.Actions)
	}
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("post-apply unexpectedly created %s", cfgPath)
	}
}

// Intent: devin adapter installs the generated VS Code color theme extension,
// retries cleanly when vscode-theme.json appears with unchanged colors.toml,
// handles JSONC comments containing braces or commented-out keys, updates
// extensions.json and .obsolete, and sets preferredDark/LightColorTheme when
// window.autoDetectColorScheme is true without changing that setting.
func TestAgentIDEAdaptersDevinApplyAndAdverse(t *testing.T) {
	requireJQ(t)
	reg := repoAdaptersDir(t)
	root := t.TempDir()
	home := filepath.Join(root, "home")
	state := filepath.Join(root, "state.json")
	t.Setenv("HOME", home)

	userDir := filepath.Join(home, ".config", "Devin", "User")
	extBase := filepath.Join(home, ".devin", "extensions")
	omarchyThemeDir := filepath.Join(home, ".local", "state", "omarchy", "current", "theme")
	for _, dir := range []string{userDir, extBase, omarchyThemeDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	settingsPath := filepath.Join(userDir, "settings.json")
	initialSettings := "// leading comment with { brace\n/* block { comment */\n{\n  // \"workbench.colorTheme\": \"CommentedOut\",\n  \"window.autoDetectColorScheme\": true,\n  \"workbench.preferredDarkColorTheme\": \"Devin Dark\",\n}\n"
	if err := os.WriteFile(settingsPath, []byte(initialSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	extensionsPath := filepath.Join(extBase, "extensions.json")
	initialExts := `[{"identifier":{"id":"example.keep"},"version":"0.1.0","relativeLocation":"example.keep"}]`
	if err := os.WriteFile(extensionsPath, []byte(initialExts), 0o644); err != nil {
		t.Fatal(err)
	}
	obsoletePath := filepath.Join(extBase, ".obsolete")
	if err := os.WriteFile(obsoletePath, []byte(`{"local.omarchy-theme-1.0.99":true}`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Adverse: missing vscode-theme.json records post_apply_pending without touching settings.json.
	colorsLight := writeColorsFile(t, root, "light", "#EEE8DA", "#263D40", "#795334")
	rep, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsLight,
		Only:        map[string]bool{"devin": true},
	})
	if err != nil {
		t.Fatalf("unexpected runner error: %v", err)
	}
	if !rep.HasErrors() {
		t.Fatalf("expected post-apply error when vscode-theme.json is missing, got %+v", rep.Actions)
	}
	gotSettings, _ := os.ReadFile(settingsPath)
	if string(gotSettings) != initialSettings {
		t.Fatalf("settings.json altered without vscode-theme.json: %q", gotSettings)
	}
	st, err := loadState(state)
	if err != nil {
		t.Fatal(err)
	}
	if !st.Managed["devin"].PostApplyPending {
		t.Fatalf("expected PostApplyPending=true in state, got %+v", st.Managed["devin"])
	}

	// Light vscode-theme.json appears while colors.toml stays IDENTICAL: retry must run.
	lightTheme := `{"name":"Omarchy","type":"light","colors":{"editor.background":"#EEE8DA"}}`
	if err := os.WriteFile(filepath.Join(omarchyThemeDir, "vscode-theme.json"), []byte(lightTheme), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsLight,
		Only:        map[string]bool{"devin": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("devin light retry with unchanged colors.toml failed: err=%v actions=%+v", err, rep.Actions)
	}
	if !rep.Actions[0].PostApply {
		t.Fatalf("expected retry action to set PostApply=true, got %+v", rep.Actions[0])
	}
	st, err = loadState(state)
	if err != nil {
		t.Fatal(err)
	}
	if st.Managed["devin"].PostApplyPending {
		t.Fatalf("expected PostApplyPending cleared after retry, got %+v", st.Managed["devin"])
	}

	sidecarBytes, err := os.ReadFile(filepath.Join(home, ".config", "Devin", "omarchy-theme.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sidecarBytes), "{theme_name}") {
		t.Fatalf("devin sidecar kept literal {theme_name}: %s", sidecarBytes)
	}

	pkgBytes, err := os.ReadFile(filepath.Join(extBase, "omarchy-theme", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		Version     string `json:"version"`
		Contributes struct {
			Themes []struct {
				Label   string `json:"label"`
				UITheme string `json:"uiTheme"`
				Watch   bool   `json:"_watch"`
			} `json:"themes"`
		} `json:"contributes"`
	}
	if err := json.Unmarshal(pkgBytes, &pkg); err != nil {
		t.Fatalf("invalid package.json: %v\n%s", err, pkgBytes)
	}
	if !strings.HasPrefix(pkg.Version, "1.0.") || len(pkg.Contributes.Themes) != 1 || pkg.Contributes.Themes[0].UITheme != "vs" || !pkg.Contributes.Themes[0].Watch {
		t.Fatalf("unexpected package.json: %+v", pkg)
	}

	if _, err := os.Stat(obsoletePath); !os.IsNotExist(err) {
		t.Fatalf("expected empty .obsolete to be removed, stat err=%v", err)
	}

	extsBytes, err := os.ReadFile(extensionsPath)
	if err != nil {
		t.Fatal(err)
	}
	var exts []struct {
		Identifier struct {
			ID string `json:"id"`
		} `json:"identifier"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(extsBytes, &exts); err != nil {
		t.Fatal(err)
	}
	if len(exts) != 2 || exts[0].Identifier.ID != "example.keep" || exts[1].Identifier.ID != "local.omarchy-theme" || exts[1].Version != pkg.Version {
		t.Fatalf("unexpected extensions.json: %+v", exts)
	}

	gotSettings, err = os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	s := string(gotSettings)
	if !strings.Contains(s, `// leading comment with { brace`) ||
		!strings.Contains(s, `/* block { comment */`) ||
		!strings.Contains(s, `// "workbench.colorTheme": "CommentedOut"`) ||
		!strings.Contains(s, `"window.autoDetectColorScheme": true`) ||
		!strings.Contains(s, "\n  \"workbench.colorTheme\": \"Omarchy\",") ||
		!strings.Contains(s, `"workbench.preferredDarkColorTheme": "Omarchy"`) ||
		!strings.Contains(s, `"workbench.preferredLightColorTheme": "Omarchy"`) {
		t.Fatalf("unexpected settings.json: %q", s)
	}

	// Third run with nothing changed is idempotent and skips post-apply.
	repUnchanged, err := Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ColorsFile:  colorsLight,
		Only:        map[string]bool{"devin": true},
	})
	if err != nil || repUnchanged.HasErrors() {
		t.Fatalf("unchanged run failed: err=%v actions=%+v", err, repUnchanged.Actions)
	}
	if repUnchanged.Actions[0].Status != StatusUnchanged || repUnchanged.Actions[0].PostApply {
		t.Fatalf("expected unchanged without post-apply, got %+v", repUnchanged.Actions[0])
	}

	// Dark apply updates uiTheme to vs-dark and bumps version.
	darkTheme := `{"name":"Omarchy","type":"dark","colors":{"editor.background":"#121519"}}`
	if err := os.WriteFile(filepath.Join(omarchyThemeDir, "vscode-theme.json"), []byte(darkTheme), 0o644); err != nil {
		t.Fatal(err)
	}
	colorsDark := writeColorsFile(t, root, "dark", "#121519", "#E6ECF2", "#5294A3")
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "nightforge",
		ColorsFile:  colorsDark,
		Only:        map[string]bool{"devin": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("devin dark apply failed: err=%v actions=%+v", err, rep.Actions)
	}
	pkgDarkBytes, _ := os.ReadFile(filepath.Join(extBase, "omarchy-theme", "package.json"))
	var pkgDark struct {
		Version     string `json:"version"`
		Contributes struct {
			Themes []struct {
				UITheme string `json:"uiTheme"`
			} `json:"themes"`
		} `json:"contributes"`
	}
	if err := json.Unmarshal(pkgDarkBytes, &pkgDark); err != nil {
		t.Fatal(err)
	}
	if pkgDark.Contributes.Themes[0].UITheme != "vs-dark" || pkgDark.Version == pkg.Version {
		t.Fatalf("expected vs-dark and updated version, got %+v (prev %s)", pkgDark, pkg.Version)
	}

	// Commented-out autoDetectColorScheme: true (alongside false) sets only workbench.colorTheme.
	manualSettings := "{\n  // \"window.autoDetectColorScheme\": true,\n  \"window.autoDetectColorScheme\": false,\n  \"editor.fontSize\": 14\n}\n"
	if err := os.WriteFile(settingsPath, []byte(manualSettings), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "manual-scheme",
		ColorsFile:  writeColorsFile(t, root, "dark", "#111317", "#E6ECF2", "#5294A3"),
		Only:        map[string]bool{"devin": true},
	})
	if err != nil || rep.HasErrors() {
		t.Fatalf("devin manual scheme apply failed: err=%v actions=%+v", err, rep.Actions)
	}
	gotManual, _ := os.ReadFile(settingsPath)
	ms := string(gotManual)
	if !strings.Contains(ms, `// "window.autoDetectColorScheme": true`) ||
		!strings.Contains(ms, `"workbench.colorTheme": "Omarchy"`) ||
		strings.Contains(ms, `"workbench.preferredDarkColorTheme"`) ||
		strings.Contains(ms, `"workbench.preferredLightColorTheme"`) {
		t.Fatalf("unexpected manual-scheme settings.json: %q", ms)
	}

	// Adverse: comment-only / malformed settings.json fails without altering bytes.
	badSettings := []byte("// { not real json }\n")
	if err := os.WriteFile(settingsPath, badSettings, 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err = Run(context.Background(), Options{
		RegistryDir: reg,
		StateFile:   state,
		HomeDir:     home,
		ThemeName:   "bad-settings",
		ColorsFile:  writeColorsFile(t, root, "dark", "#101010", "#F0F0F0", "#44AAFF"),
		Only:        map[string]bool{"devin": true},
	})
	if err != nil {
		t.Fatalf("unexpected runner error: %v", err)
	}
	if !rep.HasErrors() {
		t.Fatalf("expected post-apply error on comment-only settings.json, got %+v", rep.Actions)
	}
	afterBad, _ := os.ReadFile(settingsPath)
	if string(afterBad) != string(badSettings) {
		t.Fatalf("malformed settings.json altered: %q", afterBad)
	}
}
