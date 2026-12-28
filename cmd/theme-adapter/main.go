// theme-adapter — opt-in folder registry runner for apps Omarchy does not theme natively.
//
// Each subdirectory under --registry holding config.json is processed in sorted
// order. Enabling or disabling an app takes one folder change plus
// omarchy-theme-refresh (which invokes the additive theme-set.d hook).
//
// Usage:
//
//	theme-adapter [flags] [theme-name]
//
// Exit status: 0 when all selected adapters succeed or skip cleanly, 1 when any
// adapter refuses or fails, 2 on usage errors.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/themeadapter"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--version" {
		fmt.Fprintln(stdout, "theme-adapter", version)
		return 0
	}

	home, _ := os.UserHomeDir()
	xdgConfig := os.Getenv("XDG_CONFIG_HOME")
	if xdgConfig == "" && home != "" {
		xdgConfig = filepath.Join(home, ".config")
	}
	xdgState := os.Getenv("XDG_STATE_HOME")
	if xdgState == "" && home != "" {
		xdgState = filepath.Join(home, ".local", "state")
	}

	defaultRegistry := ""
	if xdgConfig != "" {
		defaultRegistry = filepath.Join(xdgConfig, "nightforge", "theme-adapters")
	}
	defaultState := ""
	if xdgState != "" {
		defaultState = filepath.Join(xdgState, "nightforge", "theme-adapter", "state.json")
	}

	fs := flag.NewFlagSet("theme-adapter", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		registry        = fs.String("registry", defaultRegistry, "directory containing opt-in <app>/ adapter folders")
		stateFile       = fs.String("state", defaultState, "JSON state manifest tracking registry-owned destinations")
		homeDir         = fs.String("home", home, "home directory used for ~/ expansion and protected Omarchy paths")
		themeName       = fs.String("theme", "", "theme slug passed to templates as {theme_name} and post-apply.sh (defaults to first positional arg)")
		colorCmd        = fs.String("color-cmd", "omarchy-theme-color", "command emitting tab-separated semantic colors with --all (empty parses --colors-file directly)")
		colorsFile      = fs.String("colors-file", "", "optional path to colors.toml")
		only            = fs.String("only", "", "comma-separated adapter folder names to include")
		skip            = fs.String("skip", "", "comma-separated adapter folder names to skip")
		protect         = fs.String("protect", "", "comma-separated additional protected path prefixes")
		dryRun          = fs.Bool("dry-run", false, "show the exact file set without writing, removing, or running post-apply.sh")
		format          = fs.String("format", "text", "output format: text or json")
		replaceExisting = fs.Bool("replace-existing", false, "allow adopting and replacing existing unmanaged files at destination")
		noPostApply     = fs.Bool("no-post-apply", false, "skip running optional post-apply.sh scripts")
		hookTimeout     = fs.Duration("hook-timeout", 15*time.Second, "timeout for color lookup and each post-apply.sh script")
	)

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *format != "text" && *format != "json" {
		fmt.Fprintf(stderr, "theme-adapter: invalid --format %q (want text or json)\n", *format)
		return 2
	}
	theme := *themeName
	if theme == "" && fs.NArg() > 0 {
		theme = fs.Arg(0)
	}

	opts := themeadapter.Options{
		RegistryDir:     *registry,
		StateFile:       *stateFile,
		HomeDir:         *homeDir,
		ThemeName:       theme,
		ColorCmd:        *colorCmd,
		ColorsFile:      *colorsFile,
		Only:            splitSet(*only),
		Skip:            splitSet(*skip),
		Protect:         splitList(*protect),
		DryRun:          *dryRun,
		ReplaceExisting: *replaceExisting,
		NoPostApply:     *noPostApply,
		HookTimeout:     *hookTimeout,
	}

	rep, err := themeadapter.Run(context.Background(), opts)
	if err != nil {
		fmt.Fprintln(stderr, "theme-adapter:", err)
		return 1
	}

	if err := writeReport(stdout, rep, *format); err != nil {
		fmt.Fprintln(stderr, "theme-adapter:", err)
		return 1
	}
	if rep.HasErrors() {
		return 1
	}
	return 0
}

func writeReport(w io.Writer, rep themeadapter.Report, format string) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	if rep.DryRun {
		fmt.Fprintf(w, "theme-adapter dry-run (registry=%s)\n", rep.Registry)
	}
	if len(rep.Actions) == 0 {
		fmt.Fprintln(w, "no adapters matched")
		return nil
	}
	for _, a := range rep.Actions {
		suffix := ""
		if a.PostApply {
			suffix += " [post-apply]"
		}
		if a.Reason != "" {
			suffix += " (" + a.Reason + ")"
		}
		if a.Path != "" {
			fmt.Fprintf(w, "%-10s %-20s %s%s\n", a.Status, a.Adapter, a.Path, suffix)
		} else {
			fmt.Fprintf(w, "%-10s %-20s%s\n", a.Status, a.Adapter, suffix)
		}
	}
	return nil
}

func splitList(csv string) []string {
	if csv == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(csv, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func splitSet(csv string) map[string]bool {
	items := splitList(csv)
	if len(items) == 0 {
		return nil
	}
	m := make(map[string]bool, len(items))
	for _, item := range items {
		m[item] = true
	}
	return m
}
