package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

var severities = []audit.Severity{audit.SevCritical, audit.SevHigh, audit.SevMedium, audit.SevLow, audit.SevInfo}

func cmdAssemble(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assemble", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kit := fs.String("kit", "", "kit directory")
	labelsPath := fs.String("labels", "", "label set (default: the only labels-*.json in the kit)")
	out := fs.String("out", "", "reviewer report to write (default <kit>/reviewer-report-<model>-s<seed>.md)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *kit == "" {
		fmt.Fprintln(stderr, "audit-review assemble: --kit is required")
		return 2
	}
	m, err := loadManifest(*kit)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review assemble:", err)
		return 2
	}
	if *labelsPath == "" {
		found, _ := filepath.Glob(filepath.Join(*kit, "labels-*.json"))
		if len(found) != 1 {
			fmt.Fprintf(stderr, "audit-review assemble: found %d label sets in the kit; pass --labels\n", len(found))
			return 2
		}
		*labelsPath = found[0]
	}
	l, err := loadLabels(*labelsPath)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review assemble:", err)
		return 2
	}
	if l.ReportSHA != m.ReportSHA || l.PromptSHA != m.PromptSHA {
		fmt.Fprintln(stderr, "audit-review assemble: label set was made from a different report or prompt than this kit")
		return 2
	}
	var d *audit.Diff
	if b, err := os.ReadFile(filepath.Join(*kit, "diff.json")); err == nil {
		d = &audit.Diff{}
		if err := json.Unmarshal(b, d); err != nil {
			fmt.Fprintln(stderr, "audit-review assemble: diff.json:", err)
			return 2
		}
	}
	if *out == "" {
		*out = filepath.Join(*kit, fmt.Sprintf("reviewer-report-%s-s%d.md", modelSlug(l.Model), l.Seed))
	}
	var b strings.Builder
	missing := writeReport(&b, m, l, d)
	if err := writeReplace(*out, []byte(b.String())); err != nil {
		fmt.Fprintln(stderr, "audit-review assemble:", err)
		return 1
	}
	fmt.Fprintf(stdout, "audit-review: wrote %s\n", *out)
	if missing > 0 {
		fmt.Fprintf(stderr, "audit-review assemble: %d findings have no model label; the report lists them\n", missing)
		return 1
	}
	return 0
}

func loadLabels(path string) (*Labels, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l Labels
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &l, nil
}

// writeReport renders the reviewer report. Only the Label and Reason
// columns come from the model; everything else is computed from the kit.
func writeReport(w io.Writer, m *Manifest, l *Labels, d *audit.Diff) int {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	byID := map[string]Label{}
	for _, x := range l.Labels {
		byID[x.ID] = x
	}
	labels := make([]Label, 0, len(m.Findings))
	missing := 0
	for _, f := range m.Findings {
		x, ok := byID[f.ID]
		if !ok || x.Source == "missing" {
			x = Label{FindingRef: f, Label: "UNVERIFIED", Reason: "model returned no valid label", Source: "missing"}
			missing++
		}
		x.FindingRef = f
		labels = append(labels, x)
	}

	// local-agent-audit --archive-reviewer reads this marker and refuses to
	// file the report under any other run.
	p("<!-- audit-run-id: %s -->\n# NightForge security review — run %s\n\n", m.RunID, m.RunID)
	p("- Reviewer: `%s`, seed %d, temperature 0, via audit-review %s (assembled by %s)\n", l.Model, l.Seed, l.Version, version)
	p("- Evidence: `%s` (sha256 `%s`)", m.Report, short(m.ReportSHA))
	if m.Diff != "" {
		p(", diff `%s`", m.Diff)
	}
	p("\n- Prompt sha256 `%s`; %d findings in %d chunks of at most %d\n", short(m.PromptSHA), len(m.Findings), len(m.Chunks), m.ChunkSize)
	if missing > 0 {
		p("- **%d findings have no model label** and are listed as UNVERIFIED under Unlabeled\n", missing)
	}
	p("\nLabels: CONFIRMED = evidence shows a real exposure; UNVERIFIED = evidence cannot decide; CLEAN = false positive. Severity is the scanner's. Nothing here was changed on the machine.\n")

	p("\n## Summary\n\n| Severity | Findings | CONFIRMED | UNVERIFIED | CLEAN |\n|---|---|---|---|---|\n")
	for _, s := range severities {
		c := countLabels(labels, func(x Label) bool { return x.Severity == s })
		p("| %s | %d | %d | %d | %d |\n", s, c["all"], c["CONFIRMED"], c["UNVERIFIED"], c["CLEAN"])
	}

	writeCoverage(p, m, labels)
	if d != nil {
		writeChanges(p, d, labels)
	}

	for _, group := range [][]audit.Severity{{audit.SevCritical, audit.SevHigh}, {audit.SevMedium}} {
		var rows []Label
		for _, x := range labels {
			for _, s := range group {
				if x.Severity == s {
					rows = append(rows, x)
				}
			}
		}
		names := make([]string, len(group))
		for i, s := range group {
			names[i] = string(s)
		}
		p("\n## Findings: %s\n\n", strings.Join(names, " and "))
		if len(rows) == 0 {
			p("None.\n")
			continue
		}
		p("| ID | Severity | Label | Check | Where | Reason |\n|---|---|---|---|---|---|\n")
		for _, x := range rows {
			p("| %s | %s | %s | `%s` | %s | %s |\n", x.ID, x.Severity, x.Label, x.Check, cell(where(x.FindingRef)), cell(x.Reason))
		}
	}
	writeLow(p, labels)

	p("\n## Unlabeled\n\n")
	if missing == 0 {
		p("None: the model labeled every finding.\n")
	} else {
		for _, x := range labels {
			if x.Source == "missing" {
				p("- %s [%s] `%s` %s\n", x.ID, x.Severity, x.Check, cell(where(x.FindingRef)))
			}
		}
	}

	p("\n## Proposed fixes (not applied)\n\nFor CONFIRMED critical and high findings, grouped by fix.\n\n")
	fixes := map[string][]string{}
	var order []string
	for _, x := range labels {
		if x.Label != "CONFIRMED" || !x.Severity.AtLeast(audit.SevHigh) || x.Fix == "" {
			continue
		}
		k := x.Title + " — " + genericFix(x.Fix)
		if _, ok := fixes[k]; !ok {
			order = append(order, k)
		}
		fixes[k] = append(fixes[k], x.ID)
	}
	if len(order) == 0 {
		p("None.\n")
	}
	for _, k := range order {
		p("- %s (%s)\n", cell(k), strings.Join(fixes[k], ", "))
	}

	p("\n## Needs root (operator runs these by hand)\n\n")
	for _, c := range m.RootCommands {
		p("- **%s**: `%s`\n", c.Area, c.Command)
	}
	return missing
}

func writeCoverage(p func(string, ...any), m *Manifest, labels []Label) {
	type row struct {
		title, category              string
		pass, fail, skip, findings   int
		confirmed, unverified, clean int
		skipReasons                  map[string]int
	}
	rows := map[string]*row{}
	for _, r := range m.Results {
		x := rows[r.Check]
		if x == nil {
			x = &row{title: r.Title, category: r.Category, skipReasons: map[string]int{}}
			rows[r.Check] = x
		}
		switch r.Status {
		case audit.StatusPass:
			x.pass++
		case audit.StatusFail:
			x.fail++
		default:
			x.skip++
			x.skipReasons[r.Summary]++
		}
	}
	for _, l := range labels {
		x := rows[l.Check]
		if x == nil {
			continue
		}
		x.findings++
		switch l.Label {
		case "CONFIRMED":
			x.confirmed++
		case "CLEAN":
			x.clean++
		default:
			x.unverified++
		}
	}
	p("\n## Coverage matrix\n\nEvery check auditctl knows, with how many targets it ran on. Pass/fail/skip count targets (one for system checks, one per repository for repo checks).\n\n")
	p("| Check | Category | Pass | Fail | Skip | Findings | CONFIRMED | UNVERIFIED | CLEAN |\n|---|---|---|---|---|---|---|---|---|\n")
	byCat := map[string][2][]string{}
	for _, c := range audit.Checks() {
		x := rows[c.ID]
		e := byCat[c.Category]
		if x == nil {
			p("| `%s` | %s | — | — | — | not run | | | |\n", c.ID, c.Category)
			e[1] = append(e[1], fmt.Sprintf("`%s` not run in this audit", c.ID))
			byCat[c.Category] = e
			continue
		}
		p("| `%s` | %s | %d | %d | %d | %d | %d | %d | %d |\n", c.ID, c.Category, x.pass, x.fail, x.skip, x.findings, x.confirmed, x.unverified, x.clean)
		if x.skip == 0 {
			e[0] = append(e[0], c.ID)
		} else {
			reasons := make([]string, 0, len(x.skipReasons))
			for r, n := range x.skipReasons {
				reasons = append(reasons, fmt.Sprintf("%s (%d)", r, n))
			}
			sort.Strings(reasons)
			e[1] = append(e[1], fmt.Sprintf("`%s` skipped on %d target(s): %s", c.ID, x.skip, strings.Join(reasons, "; ")))
		}
		byCat[c.Category] = e
	}
	p("\n## Class exhaustion\n\n")
	cats := make([]string, 0, len(byCat))
	for c := range byCat {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	for _, c := range cats {
		e := byCat[c]
		p("- **%s**: %d checks ran on every target", c, len(e[0]))
		if len(e[1]) == 0 {
			p("; the class is exhausted.\n")
			continue
		}
		p("; not exhausted:\n")
		for _, s := range e[1] {
			p("  - %s\n", cell(s))
		}
	}
}

func writeChanges(p func(string, ...any), d *audit.Diff, labels []Label) {
	byKey := map[string]Label{}
	for _, x := range labels {
		byKey[x.Key()] = x
	}
	p("\n## New since baseline\n\n%d findings are new since `%s`.\n\n", len(d.New), d.Baseline)
	if len(d.New) > 0 {
		p("| ID | Severity | Label | Check | Where |\n|---|---|---|---|---|\n")
		for _, c := range d.New {
			x := byKey[c.Check+"\x00"+c.Target+"\x00"+c.Finding.Title+"\x00"+c.Finding.Location]
			p("| %s | %s | %s | `%s` | %s |\n", x.ID, c.Finding.Severity, x.Label, c.Check, cell(where(FindingRef{Target: c.Target, Location: c.Finding.Location})))
		}
	}
	p("\n## Resolved since baseline\n\n%d findings are gone. Each was re-verified: its check ran again on the same target and no longer reports it.\n\n", len(d.Resolved))
	if len(d.Resolved) > 0 {
		p("| Severity | Check | Finding | Where |\n|---|---|---|---|\n")
		for _, c := range d.Resolved {
			p("| %s | `%s` | %s | %s |\n", c.Finding.Severity, c.Check, cell(c.Finding.Title), cell(where(FindingRef{Target: c.Target, Location: c.Finding.Location})))
		}
	}
}

func writeLow(p func(string, ...any), labels []Label) {
	type agg struct{ n, confirmed, unverified, clean int }
	groups := map[string]*agg{}
	var order []string
	for _, x := range labels {
		if x.Severity.AtLeast(audit.SevMedium) {
			continue
		}
		k := "`" + x.Check + "` " + x.Title
		g := groups[k]
		if g == nil {
			g = &agg{}
			groups[k] = g
			order = append(order, k)
		}
		g.n++
		switch x.Label {
		case "CONFIRMED":
			g.confirmed++
		case "CLEAN":
			g.clean++
		default:
			g.unverified++
		}
	}
	p("\n## Findings: low and info (aggregated)\n\n")
	if len(order) == 0 {
		p("None.\n")
		return
	}
	p("| Finding | Count | CONFIRMED | UNVERIFIED | CLEAN |\n|---|---|---|---|---|\n")
	for _, k := range order {
		g := groups[k]
		p("| %s | %d | %d | %d | %d |\n", cell(k), g.n, g.confirmed, g.unverified, g.clean)
	}
}

func countLabels(ls []Label, keep func(Label) bool) map[string]int {
	c := map[string]int{}
	for _, x := range ls {
		if keep(x) {
			c["all"]++
			c[x.Label]++
		}
	}
	return c
}

func where(f FindingRef) string {
	if f.Target != "" {
		return filepath.Base(f.Target) + ": " + f.Location
	}
	return f.Location
}

// genericFix drops per-file arguments so identical fixes group together.
func genericFix(fix string) string {
	if i := strings.Index(fix, " /"); i > 0 {
		return fix[:i] + " <file>"
	}
	return fix
}

func cell(s string) string {
	return strings.ReplaceAll(html.EscapeString(oneLine(s)), "|", "\\|")
}

func short(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
