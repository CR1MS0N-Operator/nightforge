package main

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

// Score compares a label set against a reference by finding key, so two
// label sets from different runs of the same evidence still line up.
type Score struct {
	Common     int
	Agree      int
	Kappa      float64
	Confusion  map[[2]string]int
	BySev      map[audit.Severity][2]int // agree, total
	Disagree   []string
	OnlyLabel  int
	OnlyRef    int
	Unanswered int // either side has no model label
}

func cmdScore(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("score", flag.ContinueOnError)
	fs.SetOutput(stderr)
	labelsPath := fs.String("labels", "", "label set to score")
	refPath := fs.String("reference", "", "reference label set")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *labelsPath == "" || *refPath == "" {
		fmt.Fprintln(stderr, "audit-review score: --labels and --reference are required")
		return 2
	}
	l, err := loadLabels(*labelsPath)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review score:", err)
		return 2
	}
	ref, err := loadLabels(*refPath)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review score:", err)
		return 2
	}
	writeScore(stdout, l, ref, score(l, ref))
	return 0
}

// occurrenceKeys keys each label by finding key plus its occurrence number,
// so findings that legitimately repeat (fetch and push of one remote) pair up
// one to one instead of collapsing.
func occurrenceKeys(ls []Label) map[string]Label {
	n := map[string]int{}
	out := map[string]Label{}
	for _, x := range ls {
		k := x.Key()
		out[fmt.Sprintf("%s\x00%d", k, n[k])] = x
		n[k]++
	}
	return out
}

func score(l, ref *Labels) Score {
	r := occurrenceKeys(ref.Labels)
	got := occurrenceKeys(l.Labels)
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	s := Score{Confusion: map[[2]string]int{}, BySev: map[audit.Severity][2]int{}}
	for _, k := range keys {
		x := got[k]
		y, ok := r[k]
		if !ok {
			s.OnlyLabel++
			continue
		}
		// A fallback label is not a judgement: count it apart, never as agreement.
		if x.Source == "missing" || y.Source == "missing" {
			s.Unanswered++
			continue
		}
		s.Common++
		s.Confusion[[2]string{y.Label, x.Label}]++
		bs := s.BySev[y.Severity]
		bs[1]++
		if x.Label == y.Label {
			s.Agree++
			bs[0]++
		} else if y.Severity.AtLeast(audit.SevHigh) {
			s.Disagree = append(s.Disagree, fmt.Sprintf("%s [%s] `%s` %s: reference %s, got %s (%s)",
				x.ID, y.Severity, x.Check, where(x.FindingRef), y.Label, x.Label, oneLine(x.Reason)))
		}
		s.BySev[y.Severity] = bs
	}
	for k := range r {
		if _, ok := got[k]; !ok {
			s.OnlyRef++
		}
	}
	sort.Strings(s.Disagree)
	if s.Common > 0 {
		po := float64(s.Agree) / float64(s.Common)
		pe := 0.0
		for _, a := range labelNames {
			ra, la := 0, 0
			for _, b := range labelNames {
				ra += s.Confusion[[2]string{a, b}]
				la += s.Confusion[[2]string{b, a}]
			}
			pe += float64(ra) / float64(s.Common) * float64(la) / float64(s.Common)
		}
		if pe < 1 {
			s.Kappa = (po - pe) / (1 - pe)
		} else {
			s.Kappa = 1
		}
	}
	return s
}

func writeScore(w io.Writer, l, ref *Labels, s Score) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f, a...) }
	p("# Label agreement: `%s` against reference `%s`\n\n", l.Model, ref.Model)
	pct := 0.0
	if s.Common > 0 {
		pct = 100 * float64(s.Agree) / float64(s.Common)
	}
	p("- Findings compared: %d (unanswered by either side: %d, only in labels: %d, only in reference: %d)\n", s.Common, s.Unanswered, s.OnlyLabel, s.OnlyRef)
	p("- Agreement: %d/%d (%.1f%%), Cohen's kappa %.3f\n\n", s.Agree, s.Common, pct, s.Kappa)
	p("| Severity | Agree | Total |\n|---|---|---|\n")
	for _, sev := range severities {
		b := s.BySev[sev]
		p("| %s | %d | %d |\n", sev, b[0], b[1])
	}
	p("\nConfusion (rows: reference, columns: labels)\n\n| | %s |\n|---|---|---|---|\n", strings.Join(labelNames, " | "))
	for _, a := range labelNames {
		p("| %s |", a)
		for _, b := range labelNames {
			p(" %d |", s.Confusion[[2]string{a, b}])
		}
		p("\n")
	}
	p("\n## Critical and high disagreements\n\n")
	if len(s.Disagree) == 0 {
		p("None.\n")
	}
	for _, d := range s.Disagree {
		p("- %s\n", cell(d))
	}
}
