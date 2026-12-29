// Command rotation-policy switches Wallpaper Reel's theme-sync hook between
// follow and hold modes through REEL_THEME_SYNC_* variables in the env file,
// without editing or removing 10-theme-sync.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	// ModeFollow lets 10-theme-sync switch themes or regenerate Aether and
	// re-sync Infinitary through Omarchy's theme-set.d hooks.
	ModeFollow = "follow"
	// ModeHold sets REEL_THEME_SYNC_OUTPUT to a sentinel connector so
	// 10-theme-sync exits 0 before media checks, locks, ffmpeg, aether, or
	// omarchy theme set.
	ModeHold = "hold"

	// HoldSentinel cannot match a real Wayland connector name, so 10-theme-sync
	// exits cleanly on every event while leaving the hook untouched.
	HoldSentinel = "__nightforge_hold__"

	envOutputKey     = "REEL_THEME_SYNC_OUTPUT"
	envPrevOutputKey = "REEL_THEME_SYNC_PREV_OUTPUT"
	envWorkspaceKey  = "REEL_THEME_SYNC_ON_WORKSPACE"
	envNoNotifyKey   = "REEL_THEME_SYNC_NO_NOTIFY"
	envConfigKey     = "REEL_THEME_SYNC_CONFIG"
)

type State struct {
	Mode         string `json:"mode"`
	ConfigPath   string `json:"config_path"`
	ConfigExists bool   `json:"config_exists"`
	Output       string `json:"output"`
	PrevOutput   string `json:"prev_output,omitempty"`
	OnWorkspace  string `json:"on_workspace,omitempty"`
	NoNotify     string `json:"no_notify,omitempty"`
	HookPath     string `json:"hook_path,omitempty"`
	HookPresent  bool   `json:"hook_present,omitempty"`
	Changed      bool   `json:"changed,omitempty"`
	DryRun       bool   `json:"dry_run,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rotation-policy", flag.ContinueOnError)
	fs.SetOutput(stderr)

	home, _ := os.UserHomeDir()
	defaultCfg := defaultConfigPath(home)
	defaultHook := ""
	if home != "" {
		defaultHook = filepath.Join(home, ".config", "omarchy", "hooks", "wallpaper-reel-changed.d", "10-theme-sync")
	}

	cfgPath := fs.String("config", defaultCfg, "Path to wallpaper-reel-theme-sync.env")
	hookPath := fs.String("hook", defaultHook, "Optional path to 10-theme-sync for read-only presence reporting")
	homeFlag := fs.String("home", home, "Base directory for protected-path checks")
	format := fs.String("format", "text", "Output format: text or json")
	dryRun := fs.Bool("dry-run", false, "Report the resulting state without writing the env file")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "rotation-policy: invalid --format %q (want text or json)\n", *format)
		return 2
	}
	if *cfgPath == "" {
		fmt.Fprintln(stderr, "rotation-policy: --config must not be empty")
		return 2
	}

	rest := fs.Args()
	cmd := "status"
	if len(rest) > 0 {
		cmd = rest[0]
	}

	var st State
	var err error
	switch cmd {
	case "status":
		if len(rest) > 1 {
			fmt.Fprintf(stderr, "rotation-policy: unexpected arguments for status: %v\n", rest[1:])
			return 2
		}
		st, err = ReadState(*cfgPath, *hookPath)
	case "set":
		if len(rest) != 2 || (rest[1] != ModeFollow && rest[1] != ModeHold) {
			fmt.Fprintln(stderr, "rotation-policy: usage: rotation-policy [flags] set <follow|hold>")
			return 2
		}
		st, err = ApplyMode(*cfgPath, *homeFlag, *hookPath, rest[1], *dryRun)
	case "toggle":
		if len(rest) != 1 {
			fmt.Fprintln(stderr, "rotation-policy: unexpected arguments for toggle")
			return 2
		}
		var cur State
		cur, err = ReadState(*cfgPath, *hookPath)
		if err == nil {
			target := ModeHold
			if cur.Mode == ModeHold {
				target = ModeFollow
			}
			st, err = ApplyMode(*cfgPath, *homeFlag, *hookPath, target, *dryRun)
		}
	default:
		fmt.Fprintf(stderr, "rotation-policy: unknown command %q (want status, set, or toggle)\n", cmd)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "rotation-policy: %v\n", err)
		return 1
	}

	if *format == "json" {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(st); err != nil {
			fmt.Fprintf(stderr, "rotation-policy: %v\n", err)
			return 1
		}
		return 0
	}

	printState(stdout, st)
	return 0
}

func defaultConfigPath(home string) string {
	if v := os.Getenv(envConfigKey); v != "" {
		return v
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "omarchy", "wallpaper-reel-theme-sync.env")
	}
	if home != "" {
		return filepath.Join(home, ".config", "omarchy", "wallpaper-reel-theme-sync.env")
	}
	return ""
}

func printState(w io.Writer, st State) {
	fmt.Fprintf(w, "mode: %s\n", st.Mode)
	fmt.Fprintf(w, "config: %s", st.ConfigPath)
	if !st.ConfigExists {
		fmt.Fprint(w, " (missing)")
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "output: %q\n", st.Output)
	if st.PrevOutput != "" {
		fmt.Fprintf(w, "prev_output: %q\n", st.PrevOutput)
	}
	if st.OnWorkspace != "" {
		fmt.Fprintf(w, "on_workspace: %s\n", st.OnWorkspace)
	}
	if st.NoNotify != "" {
		fmt.Fprintf(w, "no_notify: %s\n", st.NoNotify)
	}
	if st.HookPath != "" {
		fmt.Fprintf(w, "hook: %s (present=%v)\n", st.HookPath, st.HookPresent)
	}
	if st.DryRun {
		fmt.Fprintf(w, "dry_run: true (changed=%v)\n", st.Changed)
	}
}

// ReadState reads the current rotation policy from cfgPath without creating or
// modifying any file.
func ReadState(cfgPath, hookPath string) (State, error) {
	st := State{
		Mode:       ModeFollow,
		ConfigPath: cfgPath,
		HookPath:   hookPath,
	}
	if hookPath != "" {
		if _, err := os.Stat(hookPath); err == nil {
			st.HookPresent = true
		}
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return st, nil
		}
		return State{}, err
	}
	st.ConfigExists = true
	vals := parseValues(string(raw))
	st.Output = vals[envOutputKey]
	st.PrevOutput = vals[envPrevOutputKey]
	st.OnWorkspace = vals[envWorkspaceKey]
	st.NoNotify = vals[envNoNotifyKey]
	if st.Output == HoldSentinel {
		st.Mode = ModeHold
	}
	return st, nil
}

// ApplyMode updates cfgPath atomically to enforce target (follow or hold).
// It preserves all unrelated lines and comments, never removes any file, and
// refuses protected hook or Omarchy-owned paths.
func ApplyMode(cfgPath, home, hookPath, target string, dryRun bool) (State, error) {
	if target != ModeFollow && target != ModeHold {
		return State{}, fmt.Errorf("invalid mode %q (want %s or %s)", target, ModeFollow, ModeHold)
	}
	if err := checkAllowedConfigPath(cfgPath, home, hookPath); err != nil {
		return State{}, err
	}

	var mode os.FileMode = 0o644
	exists := false
	raw := ""
	info, err := os.Stat(cfgPath)
	if err == nil {
		exists = true
		mode = info.Mode().Perm()
		b, readErr := os.ReadFile(cfgPath)
		if readErr != nil {
			return State{}, readErr
		}
		raw = string(b)
	} else if !errors.Is(err, os.ErrNotExist) {
		return State{}, err
	}

	updated := TransformEnv(raw, target)
	changed := !exists || updated != raw

	vals := parseValues(updated)
	st := State{
		Mode:         target,
		ConfigPath:   cfgPath,
		ConfigExists: exists || (changed && !dryRun),
		Output:       vals[envOutputKey],
		PrevOutput:   vals[envPrevOutputKey],
		OnWorkspace:  vals[envWorkspaceKey],
		NoNotify:     vals[envNoNotifyKey],
		HookPath:     hookPath,
		Changed:      changed,
		DryRun:       dryRun,
	}
	if hookPath != "" {
		if _, statErr := os.Stat(hookPath); statErr == nil {
			st.HookPresent = true
		}
	}

	if dryRun || !changed {
		return st, nil
	}

	if err := writeAtomic(cfgPath, []byte(updated), mode); err != nil {
		return State{}, err
	}
	st.ConfigExists = true
	return st, nil
}

// TransformEnv computes the new env file content for target while preserving
// every unrelated line and comment verbatim.
func TransformEnv(raw, target string) string {
	lines := splitLines(raw)
	vals := parseValues(raw)
	curOut := vals[envOutputKey]
	prevOut := vals[envPrevOutputKey]

	var newOut string
	var newPrev string
	switch target {
	case ModeHold:
		newOut = HoldSentinel
		if curOut == HoldSentinel {
			if prevOut != "" && prevOut != HoldSentinel {
				newPrev = prevOut
			}
		} else if curOut != "" {
			newPrev = curOut
		}
	case ModeFollow:
		if curOut == HoldSentinel {
			if prevOut != "" && prevOut != HoldSentinel {
				newOut = prevOut
			} else {
				newOut = ""
			}
			newPrev = ""
		} else {
			newOut = curOut
			newPrev = ""
		}
	}

	out := make([]string, 0, len(lines)+2)
	wroteOut := false
	wrotePrev := false
	for _, line := range lines {
		key, _, ok := parseAssignment(line)
		if !ok {
			out = append(out, line)
			continue
		}
		switch key {
		case envOutputKey:
			if !wroteOut {
				out = append(out, formatAssignment(envOutputKey, newOut))
				wroteOut = true
			}
		case envPrevOutputKey:
			if newPrev != "" && !wrotePrev {
				out = append(out, formatAssignment(envPrevOutputKey, newPrev))
				wrotePrev = true
			}
		default:
			out = append(out, line)
		}
	}
	if !wroteOut {
		out = append(out, formatAssignment(envOutputKey, newOut))
	}
	if newPrev != "" && !wrotePrev {
		out = append(out, formatAssignment(envPrevOutputKey, newPrev))
	}
	return strings.Join(out, "\n") + "\n"
}

func splitLines(raw string) []string {
	if raw == "" {
		return nil
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.TrimSuffix(normalized, "\n")
	return strings.Split(normalized, "\n")
}

func parseValues(raw string) map[string]string {
	vals := make(map[string]string)
	for _, line := range splitLines(raw) {
		key, val, ok := parseAssignment(line)
		if ok {
			vals[key] = val
		}
	}
	return vals
}

// parseAssignment extracts simple shell KEY=VALUE lines (with optional export
// prefix and single/double quotes) used by wallpaper-reel-theme-sync.env.
func parseAssignment(line string) (string, string, bool) {
	s := strings.TrimSpace(line)
	if s == "" || strings.HasPrefix(s, "#") {
		return "", "", false
	}
	if strings.HasPrefix(s, "export ") || strings.HasPrefix(s, "export\t") {
		s = strings.TrimSpace(s[len("export"):])
	}
	eq := strings.IndexByte(s, '=')
	if eq <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(s[:eq])
	if !isShellIdent(key) {
		return "", "", false
	}
	rest := s[eq+1:]
	val := unquoteBashValue(rest)
	return key, val, true
}

func isShellIdent(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		isLetter := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isLetter {
			return false
		}
		if !isLetter && !isDigit {
			return false
		}
	}
	return len(s) > 0
}

func unquoteBashValue(s string) string {
	if len(s) == 0 {
		return ""
	}
	if s[0] == '\'' {
		var b strings.Builder
		i := 1
		for i < len(s) {
			if s[i] == '\'' {
				if i+4 <= len(s) && s[i:i+4] == `'\''` {
					b.WriteByte('\'')
					i += 4
					continue
				}
				break
			}
			b.WriteByte(s[i])
			i++
		}
		return b.String()
	}
	if s[0] == '"' {
		var b strings.Builder
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
				b.WriteByte(s[i])
				continue
			}
			if s[i] == '"' {
				break
			}
			b.WriteByte(s[i])
		}
		return b.String()
	}
	// Trim trailing unquoted shell comment preceded by whitespace.
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i])
		}
	}
	return strings.TrimSpace(s)
}

func formatAssignment(key, val string) string {
	if val == "" {
		return key + `=""`
	}
	if isPlainToken(val) {
		return key + "=" + val
	}
	// Single-quote arbitrary values so sourcing the env file cannot execute
	// shell expansions or commands.
	return key + "='" + strings.ReplaceAll(val, "'", `'\''`) + "'"
}

func isPlainToken(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9') ||
			c == '_' || c == '-' || c == '.' || c == ':' || c == '/'
		if !ok {
			return false
		}
	}
	return len(s) > 0
}

func checkAllowedConfigPath(cfgPath, home, hookPath string) error {
	absCfg, err := filepath.Abs(cfgPath)
	if err != nil {
		return err
	}
	resolved, err := resolvePathAllowMissing(absCfg)
	if err != nil {
		return err
	}
	if filepath.Base(absCfg) == "10-theme-sync" || filepath.Base(resolved) == "10-theme-sync" {
		return fmt.Errorf("refusing to modify hook %s", cfgPath)
	}
	if hookPath != "" {
		if absHook, hErr := filepath.Abs(hookPath); hErr == nil {
			resHook, rErr := resolvePathAllowMissing(absHook)
			if rErr == nil && sameOrInside(resolved, resHook) {
				return fmt.Errorf("refusing to modify hook %s", cfgPath)
			}
		}
	}

	protected := []string{"/usr/share/omarchy"}
	if home != "" {
		protected = append(protected,
			filepath.Join(home, ".config", "omarchy", "hooks"),
			filepath.Join(home, ".config", "omarchy", "themed"),
			filepath.Join(home, ".local", "state", "omarchy", "current", "theme"),
			filepath.Join(home, ".local", "state", "omarchy", "current", "theme.name"),
		)
	}
	for _, p := range protected {
		absP, pErr := filepath.Abs(p)
		if pErr != nil {
			continue
		}
		resP, rErr := resolvePathAllowMissing(absP)
		if rErr != nil {
			resP = absP
		}
		if sameOrInside(resolved, resP) || sameOrInside(absCfg, absP) {
			return fmt.Errorf("refusing to write protected path %s (under %s)", cfgPath, p)
		}
	}
	return nil
}

func resolvePathAllowMissing(path string) (string, error) {
	clean := filepath.Clean(path)
	var suffix []string
	cur := clean
	for {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return clean, nil
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
}

func sameOrInside(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func writeAtomic(target string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var nonce [6]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	tmpPath := filepath.Join(dir, ".wallpaper-reel-theme-sync."+hex.EncodeToString(nonce[:])+".tmp")
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}
