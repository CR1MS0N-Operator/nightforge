// Package audit is the reproducible NightForge host and repository security
// audit. Every check is read-only, needs no root, and records what it looked
// at as evidence so two runs on the same machine can be diffed. Anything that
// needs root is never run: RootCommands lists it for the operator instead.
package audit

import (
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
)

const SchemaVersion = "1"

type Severity string

const (
	SevInfo     Severity = "info"
	SevLow      Severity = "low"
	SevMedium   Severity = "medium"
	SevHigh     Severity = "high"
	SevCritical Severity = "critical"
)

var sevRank = map[Severity]int{SevInfo: 0, SevLow: 1, SevMedium: 2, SevHigh: 3, SevCritical: 4}

// ParseSeverity accepts a severity name, case-insensitively.
func ParseSeverity(s string) (Severity, error) {
	v := Severity(strings.ToLower(s))
	if _, ok := sevRank[v]; !ok {
		return "", fmt.Errorf("unknown severity %q (info|low|medium|high|critical)", s)
	}
	return v, nil
}

// AtLeast reports whether s is as severe as min.
func (s Severity) AtLeast(min Severity) bool { return sevRank[s] >= sevRank[min] }

type Status string

const (
	StatusPass  Status = "pass"
	StatusFail  Status = "fail"
	StatusSkip  Status = "skip"
	StatusError Status = "error"
)

// Finding is one problem a check found. Location never contains secret
// values: token matches are recorded as file:line plus the rule name.
type Finding struct {
	Severity    Severity `json:"severity"`
	Title       string   `json:"title"`
	Location    string   `json:"location,omitempty"`
	Detail      string   `json:"detail,omitempty"`
	Remediation string   `json:"remediation,omitempty"`
}

type Result struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Category   string    `json:"category"`
	Target     string    `json:"target,omitempty"`
	Status     Status    `json:"status"`
	Summary    string    `json:"summary,omitempty"`
	Findings   []Finding `json:"findings,omitempty"`
	Evidence   []string  `json:"evidence,omitempty"`
	DurationMS int64     `json:"duration_ms"`
}

func (r *Result) add(sev Severity, title, loc, detail, fix string) {
	r.Findings = append(r.Findings, Finding{Severity: sev, Title: title, Location: loc, Detail: detail, Remediation: fix})
}

func (r *Result) evidence(format string, a ...any) {
	r.Evidence = append(r.Evidence, fmt.Sprintf(format, a...))
}

func (r *Result) skip(reason string) {
	r.Status = StatusSkip
	r.Summary = reason
}

// Check is one audit step. System checks run once; repo checks run once per
// repository, with Env.Repo set.
type Check struct {
	ID       string
	Title    string
	Category string // "system" or "repo"
	Covers   string // earlier audit ids this check reproduces, e.g. "S1,S2"
	Run      func(env *Env, r *Result)
}

type Host struct {
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Kernel   string `json:"kernel"`
	Arch     string `json:"arch"`
	User     string `json:"user"`
	UID      int    `json:"uid"`
}

// Provenance records who ran the audit and with what: the pipeline kind,
// the pinned model and prompt when a local model produced or reviewed the
// evidence, and free-form operator notes. It is optional per run.
type Provenance struct {
	Kind        string `json:"kind,omitempty"`
	RunID       string `json:"run_id,omitempty"`
	Collector   string `json:"collector,omitempty"`
	Reviewer    string `json:"reviewer,omitempty"`
	Model       string `json:"model,omitempty"`
	ModelSeed   string `json:"model_seed,omitempty"`
	PromptSHA   string `json:"prompt_sha256,omitempty"`
	PromptFile  string `json:"prompt_file,omitempty"`
	RepoRev     string `json:"repo_rev,omitempty"`
	WrapperVer  string `json:"wrapper_version,omitempty"`
	ToolVersion string `json:"tool_version,omitempty"`
}

type Report struct {
	Tool          string         `json:"tool"`
	SchemaVersion string         `json:"schema_version"`
	StartedAt     time.Time      `json:"started_at"`
	FinishedAt    time.Time      `json:"finished_at"`
	Host          Host           `json:"host"`
	Home          string         `json:"home"`
	Repos         []string       `json:"repos"`
	Results       []Result       `json:"results"`
	Counts        map[string]int `json:"counts"`
	RootCommands  []RootCommand  `json:"root_commands"`
	Provenance    *Provenance    `json:"provenance,omitempty"`
}

// Options select what Run audits.
type Options struct {
	Home     string
	Repos    []string
	Only     map[string]bool // check ids or categories; empty = all
	Skip     map[string]bool
	Timeout  time.Duration // per external command
	Probe    []Endpoint    // loopback HTTP services to probe
	MaxBytes int64         // largest file the token sweeps read
}

func selected(c Check, o Options) bool {
	if o.Skip[c.ID] || o.Skip[c.Category] {
		return false
	}
	return len(o.Only) == 0 || o.Only[c.ID] || o.Only[c.Category]
}

// Checks returns every registered check in run order.
func Checks() []Check {
	return append(systemChecks(), repoChecks()...)
}

// Run executes the selected checks and returns the report.
func Run(o Options) *Report {
	if o.Timeout == 0 {
		o.Timeout = 15 * time.Second
	}
	if o.MaxBytes == 0 {
		o.MaxBytes = 2 << 20
	}
	rep := &Report{Tool: "auditctl", SchemaVersion: SchemaVersion, StartedAt: time.Now().UTC(), Home: o.Home, Repos: o.Repos}
	rep.Host = hostInfo(o)
	for _, c := range Checks() {
		if !selected(c, o) {
			continue
		}
		targets := []string{""}
		if c.Category == "repo" {
			targets = o.Repos
		}
		for _, t := range targets {
			env := &Env{Opts: o, Home: o.Home, Repo: t}
			r := Result{ID: c.ID, Title: c.Title, Category: c.Category, Target: t, Status: StatusPass}
			start := time.Now()
			func() {
				defer func() {
					if p := recover(); p != nil {
						r.Status = StatusError
						r.Summary = fmt.Sprintf("check panicked: %v", p)
					}
				}()
				c.Run(env, &r)
			}()
			r.DurationMS = time.Since(start).Milliseconds()
			if r.Status == StatusPass && len(r.Findings) > 0 {
				r.Status = StatusFail
			}
			sort.SliceStable(r.Findings, func(i, j int) bool {
				return sevRank[r.Findings[i].Severity] > sevRank[r.Findings[j].Severity]
			})
			rep.Results = append(rep.Results, r)
		}
	}
	rep.RootCommands = RootCommands()
	rep.Counts = counts(rep.Results)
	rep.FinishedAt = time.Now().UTC()
	return rep
}

func counts(rs []Result) map[string]int {
	m := map[string]int{}
	for _, r := range rs {
		m["status_"+string(r.Status)]++
		for _, f := range r.Findings {
			m[string(f.Severity)]++
		}
	}
	return m
}

// Worst returns the most severe finding in the report.
func (rep *Report) Worst() Severity {
	w := SevInfo
	for _, r := range rep.Results {
		for _, f := range r.Findings {
			if sevRank[f.Severity] > sevRank[w] {
				w = f.Severity
			}
		}
	}
	return w
}

func hostInfo(o Options) Host {
	h := Host{Arch: runtime.GOARCH, UID: os.Getuid()}
	h.Hostname, _ = os.Hostname()
	h.Kernel = strings.TrimSpace(readSmall("/proc/sys/kernel/osrelease"))
	for _, l := range strings.Split(readSmall("/etc/os-release"), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			h.OS = strings.Trim(v, `"`)
		}
	}
	h.User = os.Getenv("USER")
	return h
}
