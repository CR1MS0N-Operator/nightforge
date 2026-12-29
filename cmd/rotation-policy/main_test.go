package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestVersionedEnvMatchesFollowDefault(t *testing.T) {
	path := filepath.Join("..", "..", "dotfiles", "omarchy-user", ".config", "omarchy", "wallpaper-reel-theme-sync.env.example")
	st, err := ReadState(path, "")
	if err != nil {
		t.Fatalf("ReadState(%s): %v", path, err)
	}
	if !st.ConfigExists {
		t.Fatalf("expected versioned env file to exist at %s", path)
	}
	if st.Mode != ModeFollow {
		t.Fatalf("expected default mode %q, got %q", ModeFollow, st.Mode)
	}
	if st.Output != "" {
		t.Fatalf("expected empty default output in follow mode, got %q", st.Output)
	}
	if st.OnWorkspace != "1" {
		t.Fatalf("expected ON_WORKSPACE=1, got %q", st.OnWorkspace)
	}
	if st.NoNotify != "1" {
		t.Fatalf("expected NO_NOTIFY=1, got %q", st.NoNotify)
	}
	if out, err := exec.Command("bash", "-n", path).CombinedOutput(); err != nil {
		t.Fatalf("bash -n %s failed: %v\n%s", path, err, out)
	}
}

func TestTransformAndApplyRoundTrip(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfg := filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	initial := strings.Join([]string{
		"# user comment",
		"REEL_THEME_SYNC_ON_WORKSPACE=1",
		"REEL_THEME_SYNC_NO_NOTIFY=1",
		"REEL_THEME_SYNC_OUTPUT=DP-1",
		"",
	}, "\n")
	if err := os.WriteFile(cfg, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}

	// Dry-run must not mutate disk.
	dry, err := ApplyMode(cfg, home, "", ModeHold, true)
	if err != nil {
		t.Fatalf("dry-run hold: %v", err)
	}
	if !dry.Changed || dry.Mode != ModeHold || !dry.DryRun {
		t.Fatalf("unexpected dry-run state: %+v", dry)
	}
	afterDry, _ := os.ReadFile(cfg)
	if string(afterDry) != initial {
		t.Fatalf("dry-run mutated config:\n%s", afterDry)
	}

	// Switch to hold: saves DP-1 and preserves file mode and unrelated lines.
	held, err := ApplyMode(cfg, home, "", ModeHold, false)
	if err != nil {
		t.Fatalf("apply hold: %v", err)
	}
	if !held.Changed || held.Mode != ModeHold || held.Output != HoldSentinel || held.PrevOutput != "DP-1" {
		t.Fatalf("unexpected held state: %+v", held)
	}
	info, err := os.Stat(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected preserved perm 0600, got %o", info.Mode().Perm())
	}

	// Idempotent second hold.
	heldAgain, err := ApplyMode(cfg, home, "", ModeHold, false)
	if err != nil {
		t.Fatalf("second hold: %v", err)
	}
	if heldAgain.Changed {
		t.Fatalf("expected second hold to be a no-op")
	}

	// Switch back to follow: restores DP-1 and removes no files.
	followed, err := ApplyMode(cfg, home, "", ModeFollow, false)
	if err != nil {
		t.Fatalf("apply follow: %v", err)
	}
	if !followed.Changed || followed.Mode != ModeFollow || followed.Output != "DP-1" || followed.PrevOutput != "" {
		t.Fatalf("unexpected followed state: %+v", followed)
	}
	raw, _ := os.ReadFile(cfg)
	if !strings.Contains(string(raw), "# user comment\n") ||
		!strings.Contains(string(raw), "REEL_THEME_SYNC_ON_WORKSPACE=1\n") ||
		!strings.Contains(string(raw), "REEL_THEME_SYNC_NO_NOTIFY=1\n") {
		t.Fatalf("unrelated lines lost:\n%s", raw)
	}
	if strings.Contains(string(raw), envPrevOutputKey) {
		t.Fatalf("expected %s cleared after restoring output:\n%s", envPrevOutputKey, raw)
	}
}

func TestApplyModeRefusesProtectedPaths(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	hooksDir := filepath.Join(home, ".config", "omarchy", "hooks", "wallpaper-reel-changed.d")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}
	hookFile := filepath.Join(hooksDir, "10-theme-sync")
	if err := os.WriteFile(hookFile, []byte("#!/usr/bin/env bash\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	linkToHook := filepath.Join(tmp, "alias.env")
	if err := os.Symlink(hookFile, linkToHook); err != nil {
		t.Fatal(err)
	}

	cases := []string{
		hookFile,
		linkToHook,
		filepath.Join(home, ".config", "omarchy", "hooks", "extra.env"),
		filepath.Join(home, ".config", "omarchy", "themed", "foo.env"),
		filepath.Join(home, ".local", "state", "omarchy", "current", "theme", "colors.toml"),
		filepath.Join(home, ".local", "state", "omarchy", "current", "theme.name"),
		"/usr/share/omarchy/wallpaper-reel-theme-sync.env",
		filepath.Join(tmp, "10-theme-sync"),
	}
	for _, p := range cases {
		if _, err := ApplyMode(p, home, hookFile, ModeHold, false); err == nil {
			t.Errorf("expected refusal for protected path %s", p)
		}
	}
}

func TestShellQuotingSafety(t *testing.T) {
	tmp := t.TempDir()
	marker := filepath.Join(tmp, "pwned")
	evil := fmt.Sprintf("DP-1'; touch %s; #", marker)
	formatted := formatAssignment(envOutputKey, evil)
	envFile := filepath.Join(tmp, "test.env")
	if err := os.WriteFile(envFile, []byte(formatted+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("bash", "-euo", "pipefail", "-c", `source "$1"; printf '%s' "$REEL_THEME_SYNC_OUTPUT"`, "bash", envFile).Output()
	if err != nil {
		t.Fatalf("bash source failed: %v", err)
	}
	if string(out) != evil {
		t.Fatalf("round-trip mismatch: got %q, want %q", string(out), evil)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("shell injection executed marker file")
	}
}

func TestCLISubcommands(t *testing.T) {
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	cfg := filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")

	var out, errBuf bytes.Buffer
	if code := run([]string{"--home", home, "--config", cfg, "--format", "json", "status"}, &out, &errBuf); code != 0 {
		t.Fatalf("status exit %d: %s", code, errBuf.String())
	}
	var st State
	if err := json.Unmarshal(out.Bytes(), &st); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if st.Mode != ModeFollow || st.ConfigExists {
		t.Fatalf("unexpected initial status: %+v", st)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--home", home, "--config", cfg, "--format", "json", "toggle"}, &out, &errBuf); code != 0 {
		t.Fatalf("toggle exit %d: %s", code, errBuf.String())
	}
	if err := json.Unmarshal(out.Bytes(), &st); err != nil {
		t.Fatalf("decode toggle: %v", err)
	}
	if st.Mode != ModeHold || !st.ConfigExists || !st.Changed {
		t.Fatalf("unexpected toggle-to-hold state: %+v", st)
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--home", home, "--config", cfg, "toggle"}, &out, &errBuf); code != 0 {
		t.Fatalf("second toggle exit %d: %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "mode: follow\n") {
		t.Fatalf("expected follow mode output, got:\n%s", out.String())
	}

	// Bad invocations return exit 2.
	for _, args := range [][]string{
		{"bogus"},
		{"set"},
		{"set", "maybe"},
		{"--format", "yaml", "status"},
		{"status", "extra"},
	} {
		out.Reset()
		errBuf.Reset()
		if code := run(append([]string{"--home", home, "--config", cfg}, args...), &out, &errBuf); code != 2 {
			t.Errorf("args %v: got exit %d, want 2", args, code)
		}
	}
}

// TestPropertyModeSwitchingInvariants checks mode-switching invariants over 200
// seeded random env files and switch sequences.
// Fixed seed: 0x524f5441 ("ROTA").
func TestPropertyModeSwitchingInvariants(t *testing.T) {
	rng := rand.New(rand.NewSource(0x524f5441))
	otherLinesPool := []string{
		"# comment about rotation",
		"REEL_THEME_SYNC_ON_WORKSPACE=1",
		"REEL_THEME_SYNC_ON_WORKSPACE=0",
		"REEL_THEME_SYNC_NO_NOTIFY=1",
		"REEL_THEME_SYNC_FORCE_AETHER=1",
		"REEL_THEME_SYNC_LIGHT_MODE=0",
		"export REEL_THEME_SYNC_CACHE_MAX=48",
		"",
	}
	outputsPool := []string{"", "DP-1", "eDP-1", "HDMI-A-1", HoldSentinel}

	tmp := t.TempDir()
	for i := 0; i < 200; i++ {
		var lines []string
		var unrelated []string
		nLines := rng.Intn(8)
		for j := 0; j < nLines; j++ {
			if rng.Intn(4) == 0 {
				outVal := outputsPool[rng.Intn(len(outputsPool))]
				prefix := ""
				if rng.Intn(3) == 0 {
					prefix = "export "
				}
				switch rng.Intn(3) {
				case 0:
					lines = append(lines, prefix+envOutputKey+"="+outVal)
				case 1:
					lines = append(lines, prefix+envOutputKey+`="`+outVal+`"`)
				case 2:
					lines = append(lines, prefix+envOutputKey+"='"+outVal+"'")
				}
			} else {
				l := otherLinesPool[rng.Intn(len(otherLinesPool))]
				lines = append(lines, l)
				unrelated = append(unrelated, l)
			}
		}
		if rng.Intn(5) == 0 {
			lines = append(lines, envPrevOutputKey+"=DP-2")
		}
		initial := ""
		if len(lines) > 0 {
			initial = strings.Join(lines, "\n") + "\n"
		}

		home := filepath.Join(tmp, fmt.Sprintf("case-%d", i))
		cfg := filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")
		if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
			t.Fatal(err)
		}
		if initial != "" {
			if err := os.WriteFile(cfg, []byte(initial), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		// Record the starting pinned output (if any) when starting in follow.
		startState, err := ReadState(cfg, "")
		if err != nil {
			t.Fatalf("case %d initial ReadState: %v", i, err)
		}
		expectedPinned := ""
		if startState.Mode == ModeFollow && startState.Output != "" {
			expectedPinned = startState.Output
		} else if startState.Mode == ModeHold && startState.PrevOutput != "" && startState.PrevOutput != HoldSentinel {
			expectedPinned = startState.PrevOutput
		}

		steps := 1 + rng.Intn(6)
		for s := 0; s < steps; s++ {
			var target string
			switch rng.Intn(3) {
			case 0:
				target = ModeFollow
			case 1:
				target = ModeHold
			case 2:
				cur, rErr := ReadState(cfg, "")
				if rErr != nil {
					t.Fatalf("case %d step %d read: %v", i, s, rErr)
				}
				if cur.Mode == ModeHold {
					target = ModeFollow
				} else {
					target = ModeHold
				}
			}

			st, aErr := ApplyMode(cfg, home, "", target, false)
			if aErr != nil {
				t.Fatalf("case %d step %d ApplyMode(%s): %v", i, s, target, aErr)
			}
			// File must always exist (never deleted).
			rawBytes, readErr := os.ReadFile(cfg)
			if readErr != nil {
				t.Fatalf("case %d step %d config missing after switch: %v", i, s, readErr)
			}
			raw := string(rawBytes)

			// Verify mode/output contract.
			if target == ModeHold {
				if st.Mode != ModeHold || st.Output != HoldSentinel {
					t.Fatalf("case %d step %d hold contract violated: %+v", i, s, st)
				}
			} else {
				if st.Mode != ModeFollow || st.Output == HoldSentinel {
					t.Fatalf("case %d step %d follow contract violated: %+v", i, s, st)
				}
				if st.Output != expectedPinned {
					t.Fatalf("case %d step %d pinned output lost: got %q, want %q", i, s, st.Output, expectedPinned)
				}
			}

			// Verify exact single authoritative REEL_THEME_SYNC_OUTPUT line and
			// all unrelated lines preserved in exact order.
			outCount := 0
			var gotUnrelated []string
			for _, line := range splitLines(raw) {
				key, _, ok := parseAssignment(line)
				if ok && key == envOutputKey {
					outCount++
					continue
				}
				if ok && key == envPrevOutputKey {
					continue
				}
				gotUnrelated = append(gotUnrelated, line)
			}
			if outCount != 1 {
				t.Fatalf("case %d step %d expected 1 %s line, got %d:\n%s", i, s, envOutputKey, outCount, raw)
			}
			if !reflect.DeepEqual(gotUnrelated, unrelated) {
				t.Fatalf("case %d step %d unrelated lines changed:\ngot:  %#v\nwant: %#v", i, s, gotUnrelated, unrelated)
			}

			// Repeated same-mode switch must be strictly idempotent.
			st2, aErr2 := ApplyMode(cfg, home, "", target, false)
			if aErr2 != nil {
				t.Fatalf("case %d step %d idempotent ApplyMode(%s): %v", i, s, target, aErr2)
			}
			raw2, _ := os.ReadFile(cfg)
			if st2.Changed || string(raw2) != raw {
				t.Fatalf("case %d step %d same-mode switch was not idempotent (changed=%v)", i, s, st2.Changed)
			}
		}
	}
}

func sha256File(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestRealHookHoldAndFollow(t *testing.T) {
	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no user home dir")
	}
	hook := filepath.Join(realHome, ".config", "omarchy", "hooks", "wallpaper-reel-changed.d", "10-theme-sync")
	if _, err := os.Stat(hook); err != nil {
		t.Skip("10-theme-sync hook not installed")
	}
	hookHashBefore := sha256File(t, hook)

	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	binDir := filepath.Join(tmp, "bin")
	themesUser := filepath.Join(home, ".config", "omarchy", "themes")
	themesSystem := filepath.Join(tmp, "sys-themes")
	aetherTheme := filepath.Join(themesUser, "aether")
	themeSetDir := filepath.Join(home, ".config", "omarchy", "hooks", "theme-set.d")
	wpDir := filepath.Join(tmp, "wallpapers")
	namedThemeDir := filepath.Join(themesUser, "nord-test")
	stateDir := filepath.Join(tmp, "state")

	for _, d := range []string{binDir, themesUser, themesSystem, aetherTheme, themeSetDir, wpDir, namedThemeDir, stateDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	standaloneWP := filepath.Join(wpDir, "sunset.png")
	if err := os.WriteFile(standaloneWP, []byte("png-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	namedThemeWP := filepath.Join(namedThemeDir, "nord.png")
	if err := os.WriteFile(namedThemeWP, []byte("nord-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}

	activeThemeFile := filepath.Join(stateDir, "theme.name")
	if err := os.WriteFile(activeThemeFile, []byte("my-own-theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lastStateFile := filepath.Join(stateDir, "last")
	lockFile := filepath.Join(stateDir, "lock")
	seqFile := filepath.Join(stateDir, "seq")
	cacheDir := filepath.Join(stateDir, "cache")
	bgLink := filepath.Join(stateDir, "background")
	if err := os.Symlink(standaloneWP, bgLink); err != nil {
		t.Fatal(err)
	}

	callsLog := filepath.Join(stateDir, "calls.log")
	infinitaryLog := filepath.Join(stateDir, "infinitary.log")

	// Stub aether: records call and writes colors.toml under aetherTheme.
	aetherStub := fmt.Sprintf(`#!/usr/bin/env bash
printf 'aether %%s\n' "$*" >> %q
printf 'accent = "#88c0d0"\n' > %q
`, callsLog, filepath.Join(aetherTheme, "colors.toml"))
	if err := os.WriteFile(filepath.Join(binDir, "aether"), []byte(aetherStub), 0o755); err != nil {
		t.Fatal(err)
	}

	// Stub omarchy: records call, updates activeThemeFile, and invokes theme-set.d hooks.
	omarchyStub := fmt.Sprintf(`#!/usr/bin/env bash
printf 'omarchy %%s\n' "$*" >> %q
if [[ "${1:-}" == "theme" && "${2:-}" == "set" ]]; then
  slug="${3:-}"
  printf '%%s\n' "$slug" > %q
  for h in %q/*; do
    [[ -x "$h" ]] && "$h" "$slug"
  done
fi
`, callsLog, activeThemeFile, themeSetDir)
	if err := os.WriteFile(filepath.Join(binDir, "omarchy"), []byte(omarchyStub), 0o755); err != nil {
		t.Fatal(err)
	}

	// Stub 50-infinitary-sync inside disposable theme-set.d.
	syncHook := fmt.Sprintf(`#!/usr/bin/env bash
printf 'sync %%s\n' "${1:-}" >> %q
`, infinitaryLog)
	if err := os.WriteFile(filepath.Join(themeSetDir, "50-infinitary-sync"), []byte(syncHook), 0o755); err != nil {
		t.Fatal(err)
	}

	cfg := filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	baseEnv := "REEL_THEME_SYNC_ON_WORKSPACE=1\nREEL_THEME_SYNC_NO_NOTIFY=1\n"
	if err := os.WriteFile(cfg, []byte(baseEnv), 0o644); err != nil {
		t.Fatal(err)
	}

	runHook := func(output, reason, mediaPath string, extraEnv ...string) (string, error) {
		cmd := exec.Command("bash", hook, output, "0123456789abcdef0123456789abcdef", "still", "local", reason, "true", mediaPath)
		env := append(os.Environ(),
			"HOME="+home,
			"PATH="+binDir+":"+os.Getenv("PATH"),
			"REEL_THEME_SYNC_CONFIG="+cfg,
			"REEL_THEME_SYNC_STATE="+lastStateFile,
			"REEL_THEME_SYNC_LOCK="+lockFile,
			"REEL_THEME_SYNC_SEQ="+seqFile,
			"REEL_THEME_SYNC_CACHE="+cacheDir,
			"REEL_THEME_SYNC_AETHER_THEME="+aetherTheme,
			"REEL_THEME_SYNC_THEME_ROOT="+themesUser,
			"REEL_THEME_SYNC_BG_LINK="+bgLink,
			"REEL_THEME_SYNC_THEMES_USER="+themesUser,
			"REEL_THEME_SYNC_THEMES_SYSTEM="+themesSystem,
			"REEL_THEME_SYNC_ACTIVE_THEME="+activeThemeFile,
		)
		env = append(env, extraEnv...)
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// 1. Switch to HOLD mode (overrides caller-exported REEL_THEME_SYNC_OUTPUT=DP-1).
	if _, err := ApplyMode(cfg, home, hook, ModeHold, false); err != nil {
		t.Fatalf("set hold: %v", err)
	}
	for _, tc := range []struct {
		reason string
		media  string
	}{
		{"rotation", standaloneWP},
		{"rotation", namedThemeWP},
		{"workspace", standaloneWP},
		{"rotation", filepath.Join(wpDir, "does-not-exist.png")},
	} {
		out, err := runHook("DP-1", tc.reason, tc.media, "REEL_THEME_SYNC_OUTPUT=DP-1")
		if err != nil {
			t.Fatalf("hold mode (%s, %s) failed: %v\n%s", tc.reason, tc.media, err, out)
		}
	}
	if _, err := os.Stat(callsLog); err == nil {
		b, _ := os.ReadFile(callsLog)
		t.Fatalf("hold mode unexpectedly called tools:\n%s", b)
	}
	if _, err := os.Stat(lastStateFile); err == nil {
		t.Fatalf("hold mode unexpectedly wrote last state file")
	}
	if got, _ := os.ReadFile(activeThemeFile); strings.TrimSpace(string(got)) != "my-own-theme" {
		t.Fatalf("hold mode modified active theme: %q", got)
	}

	// 2. Switch to FOLLOW mode without removing any file.
	if _, err := ApplyMode(cfg, home, hook, ModeFollow, false); err != nil {
		t.Fatalf("set follow: %v", err)
	}
	if out, err := runHook("DP-1", "rotation", standaloneWP); err != nil {
		t.Fatalf("follow standalone failed: %v\n%s", err, out)
	}
	calls, _ := os.ReadFile(callsLog)
	if !strings.Contains(string(calls), "aether --generate ") || !strings.Contains(string(calls), "omarchy theme set wallpaper-reel-") {
		t.Fatalf("follow standalone did not run aether + omarchy theme set:\n%s", calls)
	}
	synced, _ := os.ReadFile(infinitaryLog)
	if !strings.Contains(string(synced), "sync wallpaper-reel-") {
		t.Fatalf("follow standalone did not re-sync Infinitary via theme-set.d:\n%s", synced)
	}

	// 3. Follow mode with a named theme directory switches theme and re-syncs Infinitary.
	if out, err := runHook("DP-1", "rotation", namedThemeWP); err != nil {
		t.Fatalf("follow named theme failed: %v\n%s", err, out)
	}
	synced, _ = os.ReadFile(infinitaryLog)
	if !strings.Contains(string(synced), "sync nord-test") {
		t.Fatalf("follow named theme did not re-sync Infinitary:\n%s", synced)
	}

	// 4. Switch back to HOLD mode without removing any file; active theme stays nord-test.
	if _, err := ApplyMode(cfg, home, hook, ModeHold, false); err != nil {
		t.Fatalf("set hold again: %v", err)
	}
	_ = os.Remove(callsLog)
	if out, err := runHook("DP-1", "rotation", standaloneWP); err != nil {
		t.Fatalf("second hold failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(callsLog); err == nil {
		b, _ := os.ReadFile(callsLog)
		t.Fatalf("second hold unexpectedly called tools:\n%s", b)
	}
	if got, _ := os.ReadFile(activeThemeFile); strings.TrimSpace(string(got)) != "nord-test" {
		t.Fatalf("second hold changed active theme: %q", got)
	}

	// 5. Real 10-theme-sync hook must remain byte-for-byte identical.
	hookHashAfter := sha256File(t, hook)
	if hookHashAfter != hookHashBefore {
		t.Fatalf("10-theme-sync modified: before=%s after=%s", hookHashBefore, hookHashAfter)
	}
}
