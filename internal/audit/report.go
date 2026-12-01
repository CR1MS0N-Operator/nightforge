package audit

import (
	"fmt"
	"io"
	"strings"
)

// Markdown writes the human-readable report. Results with no findings are
// listed in a compact table; findings are grouped per check.
func (rep *Report) Markdown(w io.Writer, min Severity) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("# NightForge security audit\n\n")
	p("- Host: %s (%s, kernel %s, %s)\n", rep.Host.Hostname, rep.Host.OS, rep.Host.Kernel, rep.Host.Arch)
	p("- Run: %s to %s as %s (uid %d)\n", rep.StartedAt.Format("2006-01-02 15:04:05Z"), rep.FinishedAt.Format("15:04:05Z"), rep.Host.User, rep.Host.UID)
	p("- Scope: home %s; %d repositories\n", rep.Home, len(rep.Repos))
	p("- Findings: %d critical, %d high, %d medium, %d low\n\n",
		rep.Counts["critical"], rep.Counts["high"], rep.Counts["medium"], rep.Counts["low"])

	p("## Checks\n\n| Check | Target | Status | Findings |\n|---|---|---|---|\n")
	for _, r := range rep.Results {
		n := 0
		for _, f := range r.Findings {
			if f.Severity.AtLeast(min) {
				n++
			}
		}
		status := string(r.Status)
		if r.Summary != "" {
			status += ": " + r.Summary
		}
		p("| `%s` | %s | %s | %d |\n", r.ID, target(r.Target), mdCell(status), n)
	}

	p("\n## Findings\n")
	for _, r := range rep.Results {
		var fs []Finding
		for _, f := range r.Findings {
			if f.Severity.AtLeast(min) {
				fs = append(fs, f)
			}
		}
		if len(fs) == 0 {
			continue
		}
		p("\n### %s — %s", r.Title, r.ID)
		if r.Target != "" {
			p(" (%s)", target(r.Target))
		}
		p("\n\n| Severity | Finding | Where | Detail | Fix |\n|---|---|---|---|---|\n")
		for _, f := range fs {
			p("| %s | %s | %s | %s | %s |\n", f.Severity, mdCell(f.Title), mdCell(f.Location), mdCell(f.Detail), mdCell(f.Remediation))
		}
	}

	p("\n## Needs root (run manually)\n\nauditctl never escalates. Run the read-only commands and keep the output with this report. The LUKS header backup is an optional write, not part of the read-only audit.\n\n")
	for _, c := range rep.RootCommands {
		p("- **%s**: `%s`\n  - Look for: %s\n", c.Area, c.Command, c.Look)
	}
}

func target(t string) string {
	if t == "" {
		return "host"
	}
	return t
}

func mdCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}
