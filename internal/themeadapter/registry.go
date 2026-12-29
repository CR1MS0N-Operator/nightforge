// Package themeadapter manages an opt-in folder registry of theme adapters
// for applications that Omarchy does not theme natively.
//
// Each adapter lives in its own subdirectory of the registry root and holds:
//   - config.json: {"enabled": bool, "template": string, "destination": string, ...}
//   - template file referenced by config.json (placeholders: {key} and {key.strip})
//   - optional post-apply.sh (or custom script named in "post_apply")
//
// Invariants enforced on every run:
//   - Adapter folders and removals are processed in deterministic sorted order.
//   - Destinations resolving inside protected Omarchy-owned paths are refused.
//   - Template and post-apply paths must resolve inside their adapter folder.
//   - Adapters skip absent app config directories without creating stray paths.
//   - Writes are atomic (temp file in destination dir + fsync + rename).
//   - Disable/removal deletes only files tracked in state whose content hash
//     still matches the last write, never pre-existing or user-edited files.
//   - Dry-run leaves disk and state untouched and executes no post-apply script.
package themeadapter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	// StateVersion is the schema version stored in state.json.
	StateVersion = 1

	defaultPostApply = "post-apply.sh"
	defaultTimeout   = 15 * time.Second
)

// Status classifies what happened (or would happen in dry-run) for an action.
type Status string

const (
	StatusCreate    Status = "create"
	StatusUpdate    Status = "update"
	StatusUnchanged Status = "unchanged"
	StatusRemove    Status = "remove"
	StatusSkip      Status = "skip"
	StatusKeep      Status = "keep"
	StatusRefuse    Status = "refuse"
	StatusError     Status = "error"
)

// Options configures a registry run.
type Options struct {
	RegistryDir     string
	StateFile       string
	HomeDir         string
	ThemeName       string
	ColorCmd        string
	ColorsFile      string
	Only            map[string]bool
	Skip            map[string]bool
	Protect         []string
	DryRun          bool
	ReplaceExisting bool
	NoPostApply     bool
	HookTimeout     time.Duration
}

// Config is the per-adapter config.json schema.
type Config struct {
	Enabled      *bool  `json:"enabled"`
	Template     string `json:"template"`
	Destination  string `json:"destination"`
	AppConfigDir string `json:"app_config_dir,omitempty"`
	PostApply    string `json:"post_apply,omitempty"`
}

// ManagedEntry tracks a single destination file created by this registry.
type ManagedEntry struct {
	Destination      string `json:"destination"`
	SHA256           string `json:"sha256"`
	Theme            string `json:"theme,omitempty"`
	PostApplyPending bool   `json:"post_apply_pending,omitempty"`
}

// State records destinations owned by this registry so disable/removal only
// cleans up files it wrote and never deletes an application's own config.
type State struct {
	Version int                     `json:"version"`
	Managed map[string]ManagedEntry `json:"managed"`
}

// Action describes a single planned or executed operation.
type Action struct {
	Adapter   string `json:"adapter"`
	Status    Status `json:"status"`
	Path      string `json:"path,omitempty"`
	PostApply bool   `json:"post_apply,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// Report summarizes a registry run.
type Report struct {
	Theme     string   `json:"theme,omitempty"`
	Registry  string   `json:"registry"`
	StateFile string   `json:"state_file"`
	DryRun    bool     `json:"dry_run"`
	Actions   []Action `json:"actions"`
}

// HasErrors reports whether any action refused or failed.
func (r Report) HasErrors() bool {
	for _, a := range r.Actions {
		if a.Status == StatusRefuse || a.Status == StatusError {
			return true
		}
	}
	return false
}

// DefaultProtectedPaths returns the Omarchy-owned paths that adapters may
// never write to or remove from.
func DefaultProtectedPaths(homeDir string) []string {
	paths := []string{"/usr/share/omarchy"}
	if homeDir != "" {
		home := filepath.Clean(homeDir)
		paths = append(paths,
			filepath.Join(home, ".config", "omarchy", "themed"),
			filepath.Join(home, ".config", "omarchy", "hooks", "theme-set.d"),
			filepath.Join(home, ".local", "state", "omarchy", "current", "theme"),
			filepath.Join(home, ".local", "state", "omarchy", "current", "theme.name"),
		)
	}
	return paths
}

// Run evaluates every adapter in the registry and applies or previews changes.
func Run(ctx context.Context, opts Options) (Report, error) {
	if opts.RegistryDir == "" {
		return Report{}, errors.New("registry directory is required")
	}
	if opts.StateFile == "" {
		return Report{}, errors.New("state file path is required")
	}
	if opts.HookTimeout <= 0 {
		opts.HookTimeout = defaultTimeout
	}

	regDir, err := filepath.Abs(opts.RegistryDir)
	if err != nil {
		return Report{}, fmt.Errorf("resolve registry dir: %w", err)
	}
	stateFile, err := filepath.Abs(opts.StateFile)
	if err != nil {
		return Report{}, fmt.Errorf("resolve state file: %w", err)
	}
	homeDir := opts.HomeDir
	if homeDir != "" {
		if h, err := filepath.Abs(homeDir); err == nil {
			homeDir = h
		}
	}

	rep := Report{
		Theme:     opts.ThemeName,
		Registry:  regDir,
		StateFile: stateFile,
		DryRun:    opts.DryRun,
		Actions:   []Action{},
	}

	protected, err := resolveProtectedRoots(homeDir, opts.Protect)
	if err != nil {
		return rep, fmt.Errorf("resolve protected paths: %w", err)
	}
	if err := checkNotProtected(stateFile, protected); err != nil {
		return rep, fmt.Errorf("state file %w", err)
	}

	state, err := loadState(stateFile)
	if err != nil {
		return rep, err
	}

	adapters, err := discoverAdapters(regDir)
	if err != nil {
		return rep, err
	}

	colors, colorsErr := loadColors(ctx, opts)
	colorsLoaded := colorsErr == nil
	if colorsLoaded {
		colors["theme_name"] = opts.ThemeName
	}

	present := make(map[string]bool, len(adapters))
	stateDirty := false

	for _, name := range adapters {
		present[name] = true
		if !selected(name, opts.Only, opts.Skip) {
			continue
		}

		adapterDir := filepath.Join(regDir, name)
		cfg, cfgErr := loadConfig(adapterDir)
		if cfgErr != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    filepath.Join(adapterDir, "config.json"),
				Reason:  cfgErr.Error(),
			})
			continue
		}

		// Opt-in: omitted or false means disabled.
		if cfg.Enabled == nil || !*cfg.Enabled {
			if prev, ok := state.Managed[name]; ok {
				action, removed := handleRemoval(name, prev, protected, opts.DryRun)
				rep.Actions = append(rep.Actions, action)
				if removed && !opts.DryRun {
					delete(state.Managed, name)
					stateDirty = true
				}
			} else {
				rep.Actions = append(rep.Actions, Action{
					Adapter: name,
					Status:  StatusSkip,
					Reason:  "disabled",
				})
			}
			continue
		}

		if cfg.Template == "" {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    filepath.Join(adapterDir, "config.json"),
				Reason:  "missing required field: template",
			})
			continue
		}
		if cfg.Destination == "" {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    filepath.Join(adapterDir, "config.json"),
				Reason:  "missing required field: destination",
			})
			continue
		}

		dest, err := expandAbsolute(cfg.Destination, homeDir)
		if err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    cfg.Destination,
				Reason:  err.Error(),
			})
			continue
		}

		// Refuse Omarchy-owned destinations before checking app presence or
		// reading templates so a forbidden target is always surfaced.
		if err := checkNotProtected(dest, protected); err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusRefuse,
				Path:    dest,
				Reason:  err.Error(),
			})
			continue
		}

		appDir := filepath.Dir(dest)
		if cfg.AppConfigDir != "" {
			appDir, err = expandAbsolute(cfg.AppConfigDir, homeDir)
			if err != nil {
				rep.Actions = append(rep.Actions, Action{
					Adapter: name,
					Status:  StatusError,
					Path:    cfg.AppConfigDir,
					Reason:  err.Error(),
				})
				continue
			}
		}

		info, err := os.Stat(appDir)
		if err != nil || !info.IsDir() {
			reason := fmt.Sprintf("app config dir absent: %s", appDir)
			if err == nil && !info.IsDir() {
				reason = fmt.Sprintf("app config path is not a directory: %s", appDir)
			}
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusSkip,
				Path:    dest,
				Reason:  reason,
			})
			continue
		}

		tplPath, err := resolveContainedFile(adapterDir, cfg.Template, true)
		if err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusRefuse,
				Path:    filepath.Join(adapterDir, cfg.Template),
				Reason:  err.Error(),
			})
			continue
		}

		postApplyName := cfg.PostApply
		if postApplyName == "" {
			postApplyName = defaultPostApply
		}
		postApplyRequired := cfg.PostApply != ""
		postApplyPath, err := resolveContainedFile(adapterDir, postApplyName, postApplyRequired)
		if err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusRefuse,
				Path:    filepath.Join(adapterDir, postApplyName),
				Reason:  err.Error(),
			})
			continue
		}

		if !colorsLoaded {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    dest,
				Reason:  fmt.Sprintf("load colors: %v", colorsErr),
			})
			continue
		}

		tplBytes, err := os.ReadFile(tplPath)
		if err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    tplPath,
				Reason:  err.Error(),
			})
			continue
		}

		rendered := renderTemplate(tplBytes, colors)
		newHash := sha256Hex(rendered)
		hasPostApply := postApplyPath != "" && !opts.NoPostApply

		prev, hadPrev := state.Managed[name]
		action, shouldWrite, err := planWrite(name, dest, rendered, newHash, prev, hadPrev, opts.ReplaceExisting, hasPostApply)
		if err != nil {
			rep.Actions = append(rep.Actions, Action{
				Adapter: name,
				Status:  StatusError,
				Path:    dest,
				Reason:  err.Error(),
			})
			continue
		}
		if action.Status == StatusRefuse {
			rep.Actions = append(rep.Actions, action)
			continue
		}

		// Retry a previously failed post-apply.sh even when dest is unchanged.
		retryPostApply := !shouldWrite && action.Status == StatusUnchanged && hadPrev && prev.Destination == dest && prev.PostApplyPending && hasPostApply
		shouldRunPostApply := hasPostApply && (shouldWrite || retryPostApply)
		if retryPostApply {
			action.PostApply = true
			action.Reason = "retrying pending post-apply"
		}

		if !opts.DryRun && shouldWrite {
			if err := writeFileAtomic(dest, rendered, 0o644); err != nil {
				rep.Actions = append(rep.Actions, Action{
					Adapter: name,
					Status:  StatusError,
					Path:    dest,
					Reason:  fmt.Sprintf("atomic write: %v", err),
				})
				continue
			}
		}

		rep.Actions = append(rep.Actions, action)

		if hadPrev && prev.Destination != dest {
			remAction, _ := handleRemoval(name, prev, protected, opts.DryRun)
			rep.Actions = append(rep.Actions, remAction)
		}

		postApplyFailed := false
		if !opts.DryRun && shouldRunPostApply {
			if err := runPostApply(ctx, opts.HookTimeout, postApplyPath, name, dest, opts.ThemeName, opts.ColorsFile); err != nil {
				postApplyFailed = true
				rep.Actions = append(rep.Actions, Action{
					Adapter:   name,
					Status:    StatusError,
					Path:      postApplyPath,
					PostApply: true,
					Reason:    fmt.Sprintf("post-apply failed: %v", err),
				})
			}
		}

		if !opts.DryRun && (shouldWrite || shouldRunPostApply || (action.Status == StatusUnchanged && (!hadPrev || prev.Destination != dest || prev.PostApplyPending != postApplyFailed))) {
			pending := false
			if shouldRunPostApply {
				pending = postApplyFailed
			} else if hadPrev && prev.Destination == dest {
				pending = prev.PostApplyPending
			}
			state.Managed[name] = ManagedEntry{
				Destination:      dest,
				SHA256:           newHash,
				Theme:            opts.ThemeName,
				PostApplyPending: pending,
			}
			stateDirty = true
		}
	}

	// Clean up destinations for adapters whose folders were removed from the registry.
	var removedNames []string
	for name := range state.Managed {
		if !present[name] && selected(name, opts.Only, opts.Skip) {
			removedNames = append(removedNames, name)
		}
	}
	sort.Strings(removedNames)
	for _, name := range removedNames {
		prev := state.Managed[name]
		action, removed := handleRemoval(name, prev, protected, opts.DryRun)
		rep.Actions = append(rep.Actions, action)
		if removed && !opts.DryRun {
			delete(state.Managed, name)
			stateDirty = true
		}
	}

	if !opts.DryRun && stateDirty {
		if err := saveState(stateFile, state); err != nil {
			return rep, err
		}
	}

	return rep, nil
}

func planWrite(name, dest string, rendered []byte, newHash string, prev ManagedEntry, hadPrev, replaceExisting, hasPostApply bool) (Action, bool, error) {
	fi, err := os.Lstat(dest)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Action{
				Adapter:   name,
				Status:    StatusCreate,
				Path:      dest,
				PostApply: hasPostApply,
			}, true, nil
		}
		return Action{}, false, err
	}

	if fi.IsDir() {
		return Action{
			Adapter: name,
			Status:  StatusRefuse,
			Path:    dest,
			Reason:  "destination is a directory",
		}, false, nil
	}

	managedHere := hadPrev && prev.Destination == dest
	if !managedHere && !replaceExisting {
		return Action{
			Adapter: name,
			Status:  StatusRefuse,
			Path:    dest,
			Reason:  "destination exists and is not managed by theme-adapter (pass --replace-existing to adopt)",
		}, false, nil
	}

	if fi.Mode()&os.ModeSymlink == 0 {
		existing, err := os.ReadFile(dest)
		if err != nil {
			return Action{}, false, err
		}
		if sha256Hex(existing) == newHash && bytes.Equal(existing, rendered) {
			return Action{
				Adapter:   name,
				Status:    StatusUnchanged,
				Path:      dest,
				PostApply: false,
				Reason:    "already up to date",
			}, false, nil
		}
	} else if !replaceExisting {
		return Action{
			Adapter: name,
			Status:  StatusRefuse,
			Path:    dest,
			Reason:  "destination is a symlink not managed by theme-adapter",
		}, false, nil
	}

	return Action{
		Adapter:   name,
		Status:    StatusUpdate,
		Path:      dest,
		PostApply: hasPostApply,
	}, true, nil
}

func handleRemoval(name string, prev ManagedEntry, protected []string, dryRun bool) (Action, bool) {
	if err := checkNotProtected(prev.Destination, protected); err != nil {
		return Action{
			Adapter: name,
			Status:  StatusRefuse,
			Path:    prev.Destination,
			Reason:  err.Error(),
		}, false
	}

	fi, err := os.Lstat(prev.Destination)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Action{
				Adapter: name,
				Status:  StatusSkip,
				Path:    prev.Destination,
				Reason:  "managed destination already absent",
			}, true
		}
		return Action{
			Adapter: name,
			Status:  StatusError,
			Path:    prev.Destination,
			Reason:  err.Error(),
		}, false
	}

	if fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return Action{
			Adapter: name,
			Status:  StatusKeep,
			Path:    prev.Destination,
			Reason:  "destination is no longer a managed regular file",
		}, false
	}

	data, err := os.ReadFile(prev.Destination)
	if err != nil {
		return Action{
			Adapter: name,
			Status:  StatusError,
			Path:    prev.Destination,
			Reason:  err.Error(),
		}, false
	}
	if sha256Hex(data) != prev.SHA256 {
		return Action{
			Adapter: name,
			Status:  StatusKeep,
			Path:    prev.Destination,
			Reason:  "destination modified outside theme-adapter",
		}, false
	}

	if !dryRun {
		if err := os.Remove(prev.Destination); err != nil {
			return Action{
				Adapter: name,
				Status:  StatusError,
				Path:    prev.Destination,
				Reason:  err.Error(),
			}, false
		}
	}

	return Action{
		Adapter: name,
		Status:  StatusRemove,
		Path:    prev.Destination,
		Reason:  "adapter disabled or removed",
	}, true
}

func discoverAdapters(regDir string) ([]string, error) {
	entries, err := os.ReadDir(regDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read registry dir: %w", err)
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(regDir, name)
		fi, err := os.Stat(full)
		if err != nil || !fi.IsDir() {
			continue
		}
		if _, err := os.Lstat(filepath.Join(full, "config.json")); err != nil {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

func loadConfig(adapterDir string) (Config, error) {
	cfgPath, err := resolveContainedFile(adapterDir, "config.json", true)
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse config.json: %w", err)
	}
	return cfg, nil
}

func loadState(stateFile string) (State, error) {
	st := State{
		Version: StateVersion,
		Managed: make(map[string]ManagedEntry),
	}
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return st, nil
		}
		return st, fmt.Errorf("read state file: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return st, nil
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("parse state file: %w", err)
	}
	if st.Managed == nil {
		st.Managed = make(map[string]ManagedEntry)
	}
	if st.Version == 0 {
		st.Version = StateVersion
	}
	return st, nil
}

func saveState(stateFile string, st State) error {
	if err := os.MkdirAll(filepath.Dir(stateFile), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(stateFile, data, 0o644); err != nil {
		return fmt.Errorf("write state file: %w", err)
	}
	return nil
}

func loadColors(ctx context.Context, opts Options) (map[string]string, error) {
	if opts.ColorsFile != "" && opts.ColorCmd == "" {
		data, err := os.ReadFile(opts.ColorsFile)
		if err != nil {
			return nil, err
		}
		return parseColorsTOML(data), nil
	}

	cmdName := opts.ColorCmd
	if cmdName == "" {
		cmdName = "omarchy-theme-color"
	}
	args := []string{}
	if opts.ColorsFile != "" {
		args = append(args, "--file", opts.ColorsFile)
	}
	args = append(args, "--all")

	cmdCtx, cancel := context.WithTimeout(ctx, opts.HookTimeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, cmdName, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("%s failed: %w: %s", cmdName, err, msg)
		}
		return nil, fmt.Errorf("%s failed: %w", cmdName, err)
	}
	colors := parseColorTSV(stdout.Bytes())
	if len(colors) == 0 {
		return nil, fmt.Errorf("%s returned no colors", cmdName)
	}
	if colors["background"] == "" || colors["foreground"] == "" {
		return nil, fmt.Errorf("%s returned incomplete palette (missing background or foreground)", cmdName)
	}
	return colors, nil
}

func parseColorTSV(data []byte) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" {
			out[k] = v
		}
	}
	return out
}

func parseColorsTOML(data []byte) map[string]string {
	out := make(map[string]string)
	inSection := false
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inSection = true
			continue
		}
		if inSection {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') {
			quote := v[0]
			if end := strings.IndexByte(v[1:], quote); end >= 0 {
				v = v[1 : 1+end]
			}
		} else if hash := strings.IndexByte(v, '#'); hash >= 0 {
			v = strings.TrimSpace(v[:hash])
		}
		if k != "" {
			out[k] = v
		}
	}
	return out
}

var placeholderRe = regexp.MustCompile(`\{([a-z0-9_]+)(\.strip)?\}`)

func renderTemplate(tpl []byte, colors map[string]string) []byte {
	return placeholderRe.ReplaceAllFunc(tpl, func(match []byte) []byte {
		sub := placeholderRe.FindSubmatch(match)
		key := string(sub[1])
		val, ok := colors[key]
		if !ok {
			// Leave unknown {token} untouched so CSS/JSON/shell braces survive.
			return match
		}
		if len(sub[2]) > 0 {
			val = strings.TrimPrefix(val, "#")
		}
		return []byte(val)
	})
}

func runPostApply(ctx context.Context, timeout time.Duration, script, adapter, dest, theme, colorsFile string) error {
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, "bash", script, theme, dest)
	cmd.Dir = filepath.Dir(script)
	cmd.Env = append(os.Environ(),
		"THEME_ADAPTER_NAME="+adapter,
		"THEME_ADAPTER_DEST="+dest,
		"THEME_ADAPTER_THEME="+theme,
		"THEME_ADAPTER_COLORS_FILE="+colorsFile,
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(out.String())
		if msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}

func writeFileAtomic(dest string, data []byte, perm fs.FileMode) error {
	dir := filepath.Dir(dest)
	tmp, err := os.CreateTemp(dir, ".theme-adapter-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := io.Copy(tmp, bytes.NewReader(data)); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func resolveProtectedRoots(homeDir string, extra []string) ([]string, error) {
	raw := append(DefaultProtectedPaths(homeDir), extra...)
	out := make([]string, 0, len(raw))
	for _, p := range raw {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		abs, err := expandAbsolute(p, homeDir)
		if err != nil {
			return nil, err
		}
		resolved, err := resolveRealPath(abs, 0)
		if err != nil {
			return nil, err
		}
		out = append(out, resolved)
	}
	return out, nil
}

func checkNotProtected(target string, protected []string) error {
	resolved, err := resolveRealPath(target, 0)
	if err != nil {
		return fmt.Errorf("cannot resolve path %s: %w", target, err)
	}
	for _, root := range protected {
		if isWithin(root, resolved) {
			return fmt.Errorf("path %s resolves inside protected Omarchy path %s", target, root)
		}
	}
	return nil
}

func resolveContainedFile(adapterDir, rel string, required bool) (string, error) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("path %q must be relative to adapter folder", rel)
	}
	realDir, err := filepath.EvalSymlinks(adapterDir)
	if err != nil {
		return "", fmt.Errorf("resolve adapter dir: %w", err)
	}
	realDir = filepath.Clean(realDir)

	candidate := filepath.Join(realDir, rel)
	if !isWithin(realDir, filepath.Clean(candidate)) {
		return "", fmt.Errorf("path %q escapes adapter folder", rel)
	}

	resolved, err := resolveRealPath(candidate, 0)
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", rel, err)
	}
	if !isWithin(realDir, resolved) {
		return "", fmt.Errorf("path %q resolves outside adapter folder", rel)
	}

	fi, err := os.Stat(resolved)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !required {
			return "", nil
		}
		return "", fmt.Errorf("stat %q: %w", rel, err)
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("path %q is not a regular file", rel)
	}
	return resolved, nil
}

// resolveRealPath resolves symlinks even when the leaf or trailing segments do
// not yet exist, and follows dangling symlink targets so a symlink pointing
// into a protected directory cannot slip past containment checks.
func resolveRealPath(path string, depth int) (string, error) {
	if depth > 16 {
		return "", errors.New("too many symlink levels")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)

	// Handle dangling symlink directly before falling back to parent walk.
	if fi, err := os.Lstat(abs); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if target, err := filepath.EvalSymlinks(abs); err == nil {
			return filepath.Clean(target), nil
		}
		linkTarget, err := os.Readlink(abs)
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(linkTarget) {
			linkTarget = filepath.Join(filepath.Dir(abs), linkTarget)
		}
		return resolveRealPath(linkTarget, depth+1)
	}

	var tail []string
	cur := abs
	for {
		if _, err := os.Lstat(cur); err == nil {
			resolved, err := filepath.EvalSymlinks(cur)
			if err != nil {
				return "", err
			}
			for i := len(tail) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, tail[i])
			}
			return filepath.Clean(resolved), nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return abs, nil
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}

func isWithin(root, target string) bool {
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func expandAbsolute(p, homeDir string) (string, error) {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if homeDir == "" {
			return "", fmt.Errorf("cannot expand %q without home directory", p)
		}
		if p == "~" {
			p = homeDir
		} else {
			p = filepath.Join(homeDir, p[2:])
		}
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("path %q must be absolute (or start with ~/)", p)
	}
	return filepath.Clean(p), nil
}

func selected(name string, only, skip map[string]bool) bool {
	if len(only) > 0 && !only[name] {
		return false
	}
	if skip[name] {
		return false
	}
	return true
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
