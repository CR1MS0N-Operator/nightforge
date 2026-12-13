// auditctl — reproducible, read-only host and repository security audit.
//
// Runs every check in internal/audit without root, writes JSON evidence and
// a Markdown report, and lists the privileged checks the operator must run
// by hand. Two runs on the same machine produce comparable reports;
// --baseline prints what changed since an earlier JSON report.
//
// Usage:
//
//	auditctl [flags]
//	auditctl --list
//
// Examples:
//
//	auditctl --repos-under ~/Projects --out ~/security-audit/runs
//	auditctl --only system --format md
//	auditctl --repos ~/repos/c4 --only repo --fail-on high
//	auditctl --out runs --baseline runs/latest.json
//
// Exit status: 0 when no finding reaches --fail-on, 1 when one does, 2 on
// usage errors.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

const version = "0.2.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("auditctl", version)
		return
	}
	os.Exit(run())
}

func run() int {
	home, _ := os.UserHomeDir()
	var (
		homeDir    = flag.String("home", home, "home directory to audit")
		repos      = flag.String("repos", "", "comma-separated repository paths to audit")
		reposUnder = flag.String("repos-under", "", "comma-separated directories; every git repository directly inside them is audited")
		only       = flag.String("only", "", "comma-separated check ids or categories (system, repo) to run")
		skip       = flag.String("skip", "", "comma-separated check ids or categories to skip")
		out        = flag.String("out", "", "directory for audit-<timestamp>.json/.md and latest.json/.md (default: stdout only)")
		format     = flag.String("format", "md", "stdout format when --out is unset: md or json")
		minSev     = flag.String("min-severity", "low", "lowest severity shown in the Markdown report")
		failOn     = flag.String("fail-on", "high", "exit 1 if any finding is at or above this severity (use 'none' to always exit 0)")
		baseline   = flag.String("baseline", "", "earlier JSON report to diff against")
		probe      = flag.String("probe", "", "comma-separated name=url loopback endpoints to probe (default: NightForge services)")
		provenance = flag.String("provenance", "", "JSON object or path to a JSON file recorded under 'provenance' in the report (kind, model, model_seed, prompt_sha256, ...)")
		timeout    = flag.Duration("timeout", 15*time.Second, "timeout for each external command")
		list       = flag.Bool("list", false, "list the checks and exit")
	)
	flag.Parse()

	if *list {
		for _, c := range audit.Checks() {
			covers := ""
			if c.Covers != "" {
				covers = " [" + c.Covers + "]"
			}
			fmt.Printf("%-24s %-7s %s%s\n", c.ID, c.Category, c.Title, covers)
		}
		return 0
	}

	min, err := audit.ParseSeverity(*minSev)
	if err != nil {
		fmt.Fprintln(os.Stderr, "auditctl:", err)
		return 2
	}
	var fail audit.Severity
	if *failOn != "none" {
		if fail, err = audit.ParseSeverity(*failOn); err != nil {
			fmt.Fprintln(os.Stderr, "auditctl:", err)
			return 2
		}
	}

	opts := audit.Options{Home: *homeDir, Only: set(*only), Skip: set(*skip), Timeout: *timeout}
	opts.Repos = append(splitList(*repos), discoverRepos(splitList(*reposUnder))...)
	for i, r := range opts.Repos {
		if abs, err := filepath.Abs(r); err == nil {
			opts.Repos[i] = abs
		}
	}
	for _, p := range splitList(*probe) {
		name, url, ok := strings.Cut(p, "=")
		if !ok {
			fmt.Fprintf(os.Stderr, "auditctl: --probe entry %q is not name=url\n", p)
			return 2
		}
		opts.Probe = append(opts.Probe, audit.Endpoint{Name: name, URL: url})
	}

	rep := audit.Run(opts)

	if *provenance != "" {
		p, err := parseProvenance(*provenance)
		if err != nil {
			fmt.Fprintln(os.Stderr, "auditctl: --provenance:", err)
			return 2
		}
		// auditctl owns the fields it can know for certain: its own version
		// and the run id derived from this report's start time, so the
		// timestamped evidence, latest.json and the sidecar agree.
		p.ToolVersion = version
		p.RunID = rep.StartedAt.UTC().Format("20060102T150405Z")
		rep.Provenance = p
	}

	var diff *audit.Diff
	var base *audit.Report
	var baseJSON []byte
	if *baseline != "" {
		var err error
		baseJSON, err = os.ReadFile(*baseline)
		if err != nil {
			fmt.Fprintln(os.Stderr, "auditctl: baseline:", err)
			return 2
		}
		var baseRep audit.Report
		if err := json.Unmarshal(baseJSON, &baseRep); err != nil {
			fmt.Fprintln(os.Stderr, "auditctl: baseline:", err)
			return 2
		}
		base = &baseRep
		d := audit.Compare(base, rep, *baseline)
		diff = &d
	}

	if *out != "" {
		if err := write(*out, rep, diff, min, baseJSON); err != nil {
			fmt.Fprintln(os.Stderr, "auditctl:", err)
			return 2
		}
	} else if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(struct {
			*audit.Report
			Diff *audit.Diff `json:"diff,omitempty"`
		}{rep, diff})
	} else {
		rep.Markdown(os.Stdout, min)
		printDiff(os.Stdout, diff)
	}

	fmt.Fprintf(os.Stderr, "auditctl: %d checks, %d critical, %d high, %d medium, %d low\n", len(rep.Results),
		rep.Counts["critical"], rep.Counts["high"], rep.Counts["medium"], rep.Counts["low"])
	if diff != nil {
		fmt.Fprintf(os.Stderr, "auditctl: since baseline: %d new, %d resolved\n", len(diff.New), len(diff.Resolved))
	}
	if fail != "" && rep.Worst().AtLeast(fail) && rep.Counts[string(rep.Worst())] > 0 {
		return 1
	}
	return 0
}

func write(dir string, rep *audit.Report, diff *audit.Diff, min audit.Severity, baselineJSON []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// MkdirAll does not tighten a pre-existing output directory. Evidence files
	// are 0600 either way, but the directory itself can expose run names and
	// timing metadata when left group/world-readable.
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	stamp := rep.StartedAt.Format("20060102T150405Z")
	baselineName := ""
	if diff != nil && baselineJSON != nil {
		// latest.json is overwritten by this run, so keep the baseline it
		// diffed against as its own timestamped evidence file.
		baselineName = "baseline-" + stamp + ".json"
		diff.Baseline = baselineName
	}
	js, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	var md strings.Builder
	rep.Markdown(&md, min)
	printDiff(&md, diff)
	files := map[string][]byte{
		"audit-" + stamp + ".json": js, "latest.json": js,
		"audit-" + stamp + ".md": []byte(md.String()), "latest.md": []byte(md.String()),
	}
	if rep.Provenance != nil {
		if pj, err := json.MarshalIndent(rep.Provenance, "", "  "); err == nil {
			files["provenance.json"] = append(pj, '\n')
		}
	} else if _, err := os.Lstat(filepath.Join(dir, "provenance.json")); err == nil {
		// A plain auditctl run must not leave the previous run's provenance
		// beside evidence it did not produce.
		if err := os.Remove(filepath.Join(dir, "provenance.json")); err != nil {
			fmt.Fprintln(os.Stderr, "auditctl: removing stale provenance.json:", err)
		}
	}
	if baselineName != "" {
		files[baselineName] = baselineJSON
	}
	if diff != nil {
		dj, _ := json.MarshalIndent(diff, "", "  ")
		files["diff-"+stamp+".json"] = dj
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		// Reports name credential locations, so they stay owner-only.
		if err := writePrivate(filepath.Join(dir, n), files[n]); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "auditctl: wrote %s\n", filepath.Join(dir, "audit-"+stamp+".{json,md}"))
	return nil
}

// parseProvenance reads provenance either inline (a JSON object) or from a
// file path, so wrappers and operators can record model/prompt/seed without
// hand-editing reports.
func parseProvenance(s string) (*audit.Provenance, error) {
	var data []byte
	if st, err := os.Stat(s); err == nil && !st.IsDir() {
		var err error
		data, err = os.ReadFile(s)
		if err != nil {
			return nil, err
		}
	} else {
		data = []byte(s)
	}
	var p audit.Provenance
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%v", err)
	}
	return &p, nil
}

// writePrivate replaces path with a new 0600 file. It writes a temp file in
// the same directory and renames it over path, so an existing file's mode is
// not kept and a symlink planted at path is replaced rather than followed.
func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".auditctl-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func printDiff(w interface{ Write([]byte) (int, error) }, d *audit.Diff) {
	if d == nil {
		return
	}
	fmt.Fprintf(w, "\n## Changes since %s\n\n%d new, %d resolved\n", d.Baseline, len(d.New), len(d.Resolved))
	for _, c := range d.New {
		fmt.Fprintf(w, "- new %s `%s` %s: %s\n", c.Finding.Severity, c.Check, c.Finding.Location, c.Finding.Title)
	}
	for _, c := range d.Resolved {
		fmt.Fprintf(w, "- resolved %s `%s` %s: %s\n", c.Finding.Severity, c.Check, c.Finding.Location, c.Finding.Title)
	}
}

func splitList(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, os.ExpandEnv(strings.Replace(v, "~", os.Getenv("HOME"), 1)))
		}
	}
	return out
}

func set(s string) map[string]bool {
	m := map[string]bool{}
	for _, v := range splitList(s) {
		m[v] = true
	}
	return m
}

func discoverRepos(dirs []string) []string {
	var out []string
	for _, d := range dirs {
		ents, err := os.ReadDir(d)
		if err != nil {
			fmt.Fprintf(os.Stderr, "auditctl: --repos-under %s: %v\n", d, err)
			continue
		}
		for _, e := range ents {
			p := filepath.Join(d, e.Name())
			if _, err := os.Stat(filepath.Join(p, ".git")); err == nil {
				out = append(out, p)
			}
		}
	}
	return out
}
