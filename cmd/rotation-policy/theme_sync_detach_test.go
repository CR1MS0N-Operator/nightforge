package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func versionedThemeSyncHook(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "dotfiles", "omarchy-user", ".config", "omarchy", "hooks", "wallpaper-reel-changed.d", "10-theme-sync")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("versioned 10-theme-sync missing at %s: %v", path, err)
	}
	return path
}

type hookTestEnv struct {
	home            string
	binDir          string
	namedThemeWP    string
	standaloneWP    string
	activeThemeFile string
	callsLog        string
	systemdRunLog   string
	env             []string
}

func setupThemeSyncEnv(t *testing.T, withSystemdRunStub bool) *hookTestEnv {
	t.Helper()
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	binDir := filepath.Join(tmp, "bin")
	themesUser := filepath.Join(home, ".config", "omarchy", "themes")
	themesSystem := filepath.Join(tmp, "sys-themes")
	aetherTheme := filepath.Join(themesUser, "aether")
	wpDir := filepath.Join(tmp, "wallpapers")
	namedThemeDir := filepath.Join(themesUser, "nord-test")
	stateDir := filepath.Join(tmp, "state")

	for _, d := range []string{binDir, themesUser, themesSystem, aetherTheme, wpDir, namedThemeDir, stateDir} {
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
	if err := os.WriteFile(activeThemeFile, []byte("initial-theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bgLink := filepath.Join(stateDir, "background")
	if err := os.Symlink(standaloneWP, bgLink); err != nil {
		t.Fatal(err)
	}

	callsLog := filepath.Join(stateDir, "calls.log")
	systemdRunLog := filepath.Join(stateDir, "systemd-run.log")

	aetherStub := fmt.Sprintf(`#!/usr/bin/env bash
printf 'aether %%s\n' "$*" >> %q
printf 'accent = "#88c0d0"\n' > %q
`, callsLog, filepath.Join(aetherTheme, "colors.toml"))
	if err := os.WriteFile(filepath.Join(binDir, "aether"), []byte(aetherStub), 0o755); err != nil {
		t.Fatal(err)
	}

	omarchyStub := fmt.Sprintf(`#!/usr/bin/env bash
nnp="$(awk '/^NoNewPrivs:/ {print $2}' /proc/self/status 2>/dev/null || printf 'unknown')"
printf 'omarchy nnp=%%s args=%%s\n' "$nnp" "$*" >> %q
if [[ "${OMARCHY_STUB_FAIL:-0}" == "1" ]]; then
  exit 17
fi
if [[ "${1:-}" == "theme" && "${2:-}" == "set" ]]; then
  printf '%%s\n' "${3:-}" > %q
fi
`, callsLog, activeThemeFile)
	if err := os.WriteFile(filepath.Join(binDir, "omarchy"), []byte(omarchyStub), 0o755); err != nil {
		t.Fatal(err)
	}

	if withSystemdRunStub {
		systemdRunStub := fmt.Sprintf(`#!/usr/bin/env bash
printf '%%s\n' "$*" >> %q
while [[ $# -gt 0 ]]; do
  if [[ "$1" == "--" ]]; then
    shift
    break
  fi
  shift
done
exec "$@"
`, systemdRunLog)
		if err := os.WriteFile(filepath.Join(binDir, "systemd-run"), []byte(systemdRunStub), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	cfg := filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte("REEL_THEME_SYNC_ON_WORKSPACE=1\nREEL_THEME_SYNC_NO_NOTIFY=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(),
		"HOME="+home,
		"PATH="+binDir+":"+os.Getenv("PATH"),
		"UNRELATED_SECRET_TOKEN=do-not-leak-to-systemd-run-argv",
		"REEL_THEME_SYNC_CONFIG="+cfg,
		"REEL_THEME_SYNC_STATE="+filepath.Join(stateDir, "last"),
		"REEL_THEME_SYNC_LOCK="+filepath.Join(stateDir, "lock"),
		"REEL_THEME_SYNC_SEQ="+filepath.Join(stateDir, "seq"),
		"REEL_THEME_SYNC_CACHE="+filepath.Join(stateDir, "cache"),
		"REEL_THEME_SYNC_AETHER_THEME="+aetherTheme,
		"REEL_THEME_SYNC_THEME_ROOT="+themesUser,
		"REEL_THEME_SYNC_BG_LINK="+bgLink,
		"REEL_THEME_SYNC_THEMES_USER="+themesUser,
		"REEL_THEME_SYNC_THEMES_SYSTEM="+themesSystem,
		"REEL_THEME_SYNC_ACTIVE_THEME="+activeThemeFile,
	)

	return &hookTestEnv{
		home:            home,
		binDir:          binDir,
		namedThemeWP:    namedThemeWP,
		standaloneWP:    standaloneWP,
		activeThemeFile: activeThemeFile,
		callsLog:        callsLog,
		systemdRunLog:   systemdRunLog,
		env:             env,
	}
}

// TestThemeSyncHookDetachesUnderNoNewPrivs verifies that when 10-theme-sync
// runs under NoNewPrivileges=yes (reproduced with setpriv --no-new-privs), it
// detaches omarchy theme set into a transient systemd-run --user service
// (never --scope) with allowlisted environment forwarding and
// OMARCHY_THEME_WAIT=1, while leaving normal NoNewPrivs=0 runs direct.
func TestThemeSyncHookDetachesUnderNoNewPrivs(t *testing.T) {
	hook := versionedThemeSyncHook(t)
	if out, err := exec.Command("bash", "-n", hook).CombinedOutput(); err != nil {
		t.Fatalf("bash -n %s failed: %v\n%s", hook, err, out)
	}
	if _, err := exec.LookPath("setpriv"); err != nil {
		t.Skip("setpriv not available")
	}

	// 1. Normal NoNewPrivs=0 invocation calls omarchy directly without systemd-run.
	directEnv := setupThemeSyncEnv(t, true)
	cmd := exec.Command("bash", hook, "DP-1", "0123456789abcdef0123456789abcdef", "still", "local", "rotation", "true", directEnv.namedThemeWP)
	cmd.Env = directEnv.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("direct named-theme sync failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(directEnv.systemdRunLog); err == nil {
		b, _ := os.ReadFile(directEnv.systemdRunLog)
		t.Fatalf("expected no systemd-run call when NoNewPrivs=0, got:\n%s", b)
	}
	if got, _ := os.ReadFile(directEnv.activeThemeFile); strings.TrimSpace(string(got)) != "nord-test" {
		t.Fatalf("direct sync did not apply nord-test: got %q", got)
	}

	// 2. NoNewPrivs=1 named theme detaches through transient systemd-run --user service.
	nnpEnv := setupThemeSyncEnv(t, true)
	cmd = exec.Command("setpriv", "--no-new-privs", "bash", hook, "DP-1", "0123456789abcdef0123456789abcdef", "still", "local", "rotation", "true", nnpEnv.namedThemeWP)
	cmd.Env = nnpEnv.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("NoNewPrivs named-theme sync failed: %v\n%s", err, out)
	}
	srBytes, err := os.ReadFile(nnpEnv.systemdRunLog)
	if err != nil {
		t.Fatalf("expected systemd-run to be invoked under NoNewPrivs=1: %v", err)
	}
	srLine := string(srBytes)
	for _, want := range []string{"--user", "--pipe", "--wait", "--collect", "--quiet", "--setenv=HOME=" + nnpEnv.home, "--setenv=OMARCHY_THEME_WAIT=1", "-- " + filepath.Join(nnpEnv.binDir, "omarchy") + " theme set nord-test"} {
		if !strings.Contains(srLine, want) {
			t.Fatalf("systemd-run invocation missing %q:\n%s", want, srLine)
		}
	}
	if strings.Contains(srLine, "--scope") {
		t.Fatalf("systemd-run must not use --scope (inherits NoNewPrivs=1):\n%s", srLine)
	}
	if strings.Contains(srLine, "UNRELATED_SECRET_TOKEN") || strings.Contains(srLine, "do-not-leak") {
		t.Fatalf("systemd-run argv leaked non-allowlisted env var:\n%s", srLine)
	}
	if got, _ := os.ReadFile(nnpEnv.activeThemeFile); strings.TrimSpace(string(got)) != "nord-test" {
		t.Fatalf("detached sync did not apply nord-test: got %q", got)
	}

	// 3. NoNewPrivs=1 Aether standalone wallpaper also detaches apply_cached_theme.
	cmd = exec.Command("setpriv", "--no-new-privs", "bash", hook, "DP-1", "fedcba9876543210fedcba9876543210", "still", "local", "rotation", "true", nnpEnv.standaloneWP)
	cmd.Env = nnpEnv.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("NoNewPrivs Aether sync failed: %v\n%s", err, out)
	}
	srBytes, _ = os.ReadFile(nnpEnv.systemdRunLog)
	if !strings.Contains(string(srBytes), "theme set wallpaper-reel-") {
		t.Fatalf("expected Aether theme apply to detach via systemd-run:\n%s", srBytes)
	}

	// 4. Failing detached omarchy theme set propagates failure without double-running.
	failEnv := setupThemeSyncEnv(t, true)
	cmd = exec.Command("setpriv", "--no-new-privs", "bash", hook, "DP-1", "0123456789abcdef0123456789abcdef", "still", "local", "rotation", "true", failEnv.namedThemeWP)
	cmd.Env = append(append([]string{}, failEnv.env...), "OMARCHY_STUB_FAIL=1")
	if err := cmd.Run(); err == nil {
		t.Fatalf("expected non-zero exit when detached omarchy theme set fails")
	}
	calls, _ := os.ReadFile(failEnv.callsLog)
	if count := strings.Count(string(calls), "omarchy "); count != 1 {
		t.Fatalf("expected omarchy to run once on failure, ran %d times:\n%s", count, calls)
	}
}

// TestThemeSyncHookLiveSystemdRunClearsNoNewPrivs exercises real systemd-run
// --user when a user manager is active, proving the detached omarchy process
// starts with NoNewPrivs=0 even when 10-theme-sync runs under setpriv
// --no-new-privs.
func TestThemeSyncHookLiveSystemdRunClearsNoNewPrivs(t *testing.T) {
	hook := versionedThemeSyncHook(t)
	if _, err := exec.LookPath("setpriv"); err != nil {
		t.Skip("setpriv not available")
	}
	if _, err := exec.LookPath("systemd-run"); err != nil {
		t.Skip("systemd-run not available")
	}
	if err := exec.Command("systemd-run", "--user", "--pipe", "--wait", "--collect", "--quiet", "/usr/bin/true").Run(); err != nil {
		t.Skipf("systemd --user manager unavailable in this environment: %v", err)
	}

	liveEnv := setupThemeSyncEnv(t, false)
	cmd := exec.Command("setpriv", "--no-new-privs", "bash", hook, "DP-1", "0123456789abcdef0123456789abcdef", "still", "local", "rotation", "true", liveEnv.namedThemeWP)
	cmd.Env = liveEnv.env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("live systemd-run detached sync failed: %v\n%s", err, out)
	}
	calls, err := os.ReadFile(liveEnv.callsLog)
	if err != nil {
		t.Fatalf("read calls log: %v", err)
	}
	if !strings.Contains(string(calls), "omarchy nnp=0 args=theme set nord-test") {
		t.Fatalf("expected detached omarchy to observe NoNewPrivs=0, got:\n%s", calls)
	}
}
