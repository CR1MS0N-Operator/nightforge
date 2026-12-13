// local-agent-audit runs the standard read-only auditctl pass for the
// local-agent security audit: collector model collects evidence, a reviewer
// model reads it, and the operator runs the privileged checks by hand.
//
// Every run records provenance — pipeline kind, pinned model and seed, prompt
// template hash, build revision and tool versions — passed to auditctl inline
// so the embedded report and the provenance.json sidecar always agree. Model
// and prompt values come from flags or the SECURITY_AUDIT_* environment
// variables; nothing here chooses them.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

const version = "0.2.0"

func main() {
	fs := flag.NewFlagSet("local-agent-audit", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	archiveReviewer := fs.String("archive-reviewer", "", "file a reviewer-model report into the run directory that latest.json names, without re-running the audit")
	reviewerReport := fs.String("reviewer-report", "", "copy this reviewer-model report into the run directory after auditctl finishes, even when the audit failed")
	kind := fs.String("kind", "", "pipeline kind recorded in provenance (e.g. auditctl, deep-dive); default SECURITY_AUDIT_KIND or auditctl")
	model := fs.String("model", "", "pinned model name recorded in provenance (default SECURITY_AUDIT_MODEL)")
	modelSeed := fs.String("model-seed", "", "pinned model seed/temperature recorded in provenance (default SECURITY_AUDIT_MODEL_SEED)")
	promptFile := fs.String("prompt-file", "", "fixed prompt template used for this run (default SECURITY_AUDIT_PROMPT_FILE)")
	collector := fs.String("collector", "", "collector role label (default SECURITY_AUDIT_COLLECTOR)")
	reviewer := fs.String("reviewer", "", "reviewer role label (default SECURITY_AUDIT_REVIEWER)")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if *showVersion {
		fmt.Println("local-agent-audit", version)
		return
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: local-agent-audit [--reviewer-report FILE] [--archive-reviewer FILE] [--kind KIND] [--model M] [--model-seed S] [--prompt-file F]")
		os.Exit(2)
	}
	if *archiveReviewer != "" {
		if *reviewerReport != "" {
			fmt.Fprintln(os.Stderr, "local-agent-audit: --archive-reviewer and --reviewer-report are mutually exclusive")
			os.Exit(2)
		}
		os.Exit(archiveReviewerReport(os.Getenv, os.Stdout, os.Stderr, *archiveReviewer))
	}
	os.Exit(runEnv(os.Getenv, os.Stdout, os.Stderr, os.Getuid, *kind, *model, *modelSeed, *promptFile, *collector, *reviewer, *reviewerReport))
}

// archiveReviewerReport files a reviewer report as reviewer-<run-id>.md next
// to the evidence latest.json names, without re-running the audit. The run
// id comes from latest.json itself — its provenance.run_id or its
// started_at — never from file mtimes, so restoring an old timestamped file
// cannot redirect the filing.
func archiveReviewerReport(getenv func(string) string, stdout, stderr io.Writer, src string) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	outDir := envOr(getenv, "SECURITY_AUDIT_OUT", filepath.Join(home, "security-audit", "runs"))
	runID, err := latestRunID(filepath.Join(outDir, "latest.json"), outDir)
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	dst := filepath.Join(outDir, "reviewer-"+runID+".md")
	if st, err := os.Lstat(dst); err == nil {
		fmt.Fprintf(stderr, "local-agent-audit: %s already exists; refusing to overwrite an earlier review\n", dst)
		if st.Mode()&os.ModeSymlink != 0 {
			fmt.Fprintln(stderr, "local-agent-audit: destination is a symlink; remove it by hand if the overwrite is intended")
		}
		return 1
	}
	b, err := os.ReadFile(src)
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", err)
		return 2
	}
	if err := checkReviewRun(b, runID); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 1
	}
	if err := writePrivate(dst, b); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 1
	}
	fmt.Fprintf(stdout, "local-agent-audit: filed %s\n", dst)
	return 0
}

func runEnv(getenv func(string) string, stdout, stderr io.Writer, getuid func() int,
	kind, model, modelSeed, promptFile, collector, reviewer, reviewerReport string) int {

	if getuid() == 0 {
		fmt.Fprintln(stderr, "local-agent-audit: run as the operator's user, not root")
		return 2
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	outDir := envOr(getenv, "SECURITY_AUDIT_OUT", filepath.Join(home, "security-audit", "runs"))
	reposUnder := envOr(getenv, "SECURITY_AUDIT_REPOS_UNDER", filepath.Join(home, "Projects"))
	failOn := envOr(getenv, "SECURITY_AUDIT_FAIL_ON", "none")
	if _, err := exec.LookPath("auditctl"); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: auditctl not found; build or install cmd/auditctl first")
		return 2
	}
	if err := os.MkdirAll(outDir, 0o700); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	if err := os.Chmod(outDir, 0o700); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}

	reposUnderExists := isDir(reposUnder)
	if !reposUnderExists {
		fmt.Fprintf(stderr, "local-agent-audit: %s not found; running a host-only audit\n", reposUnder)
	}
	latest := filepath.Join(outDir, "latest.json")
	baseline := ""
	if isFile(latest) {
		baseline = latest
	} else {
		fmt.Fprintln(stderr, "local-agent-audit: no previous latest.json; this is the baseline run")
	}

	// All provenance the wrapper knows is fixed before launch and passed to
	// auditctl inline: no shared file, so overlapping runs cannot cross
	// inputs, and the embedded report matches the sidecar exactly.
	prov := buildProvenance(getenv, stderr, kind, model, modelSeed, promptFile, collector, reviewer)
	prov.RunID = runIDFor(time.Now().UTC())
	prov.RepoRev = buildRevision()
	prov.ToolVersion = auditctlVersion()
	provJSON, err := json.Marshal(prov)
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: provenance:", err)
		return 2
	}

	args := auditArgs(outDir, reposUnder, failOn, baseline, reposUnderExists, string(provJSON))
	cmd := exec.Command("auditctl", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	runErr := cmd.Run()
	exitCode := 0
	if runErr != nil {
		if exit, ok := runErr.(*exec.ExitError); ok {
			exitCode = exit.ExitCode()
		} else {
			fmt.Fprintln(stderr, "local-agent-audit:", runErr)
			exitCode = 1
		}
	}

	// File the reviewer report only against evidence this run actually
	// published: a failed auditctl can exit before writing latest.json, and
	// the stale report there belongs to an earlier run.
	if reviewerReport != "" {
		published, pubErr := publishedThisRun(latest, prov)
		if pubErr != nil {
			fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", pubErr)
			if exitCode == 0 {
				exitCode = 1
			}
		} else if !published {
			fmt.Fprintln(stderr, "local-agent-audit: WARNING: auditctl did not publish new evidence; not filing reviewer report against a previous run")
		} else {
			runID, idErr := latestRunID(latest, outDir)
			if idErr != nil {
				fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", idErr)
				if exitCode == 0 {
					exitCode = 1
				}
			} else if err := fileReviewerReport(reviewerReport, outDir, runID); err != nil {
				fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", err)
				if exitCode == 0 {
					exitCode = 1
				}
			}
		}
	}
	if runErr != nil || exitCode != 0 {
		return exitCode
	}

	summarizeRun(latest, stderr)

	fmt.Fprintf(stdout, "local-agent-audit: report %s\n", filepath.Join(outDir, "latest.md"))
	fmt.Fprintf(stdout, "local-agent-audit: evidence %s\n", filepath.Join(outDir, "latest.json"))
	fmt.Fprintf(stdout, "local-agent-audit: provenance %s\n", filepath.Join(outDir, "provenance.json"))
	fmt.Fprintln(stdout, "local-agent-audit: hand the read-only Needs root commands to the operator; do not run the LUKS header backup unless separately approved")
	return 0
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// runIDFor is the run identifier shared by the timestamped evidence files,
// latest.json and reviewer-<run-id>.md: the same UTC stamp auditctl derives
// from the report's started_at, second granularity.
func runIDFor(t time.Time) string {
	return t.UTC().Format("20060102T150405Z")
}

// buildProvenance assembles the run's provenance record from flags and
// SECURITY_AUDIT_* environment variables. PromptSHA is computed from
// --prompt-file when given so the exact template bytes are pinned; an
// unreadable prompt file is a loud warning, never a silent hash loss.
func buildProvenance(getenv func(string) string, stderr io.Writer, kind, model, modelSeed, promptFile, collector, reviewer string) *audit.Provenance {
	p := &audit.Provenance{
		Kind:       firstNonEmpty(kind, getenv("SECURITY_AUDIT_KIND"), "auditctl"),
		Collector:  firstNonEmpty(collector, getenv("SECURITY_AUDIT_COLLECTOR")),
		Reviewer:   firstNonEmpty(reviewer, getenv("SECURITY_AUDIT_REVIEWER")),
		Model:      firstNonEmpty(model, getenv("SECURITY_AUDIT_MODEL")),
		ModelSeed:  firstNonEmpty(modelSeed, getenv("SECURITY_AUDIT_MODEL_SEED")),
		PromptFile: firstNonEmpty(promptFile, getenv("SECURITY_AUDIT_PROMPT_FILE")),
		WrapperVer: version,
	}
	if p.PromptFile != "" {
		b, err := os.ReadFile(p.PromptFile)
		if err != nil {
			fmt.Fprintf(stderr, "local-agent-audit: WARNING: prompt file %s unreadable (%v); run is not reproducible\n", p.PromptFile, err)
		} else {
			sum := sha256.Sum256(b)
			p.PromptSHA = hex.EncodeToString(sum[:])
		}
	}
	return p
}

// publishedThisRun reports whether latest.json is evidence this run wrote:
// its provenance.model must match what we sent auditctl. A findings-based
// failure still publishes, so exit code alone is not the signal.
func publishedThisRun(latest string, prov *audit.Provenance) (bool, error) {
	b, err := os.ReadFile(latest)
	if err != nil {
		return false, err
	}
	var rep audit.Report
	if err := json.Unmarshal(b, &rep); err != nil {
		return false, err
	}
	if rep.Provenance == nil {
		return false, nil
	}
	// Match on the caller-controlled fields; auditctl overwrites run_id and
	// tool_version, and kind defaults to "auditctl" so it is never empty.
	return rep.Provenance.Kind == prov.Kind &&
		rep.Provenance.Model == prov.Model &&
		rep.Provenance.PromptSHA == prov.PromptSHA, nil
}

// latestRunID resolves the run a reviewer report belongs to: the
// provenance.run_id or started_at recorded in latest.json, falling back to
// the newest timestamped evidence file only when latest.json is unusable.
func latestRunID(latest, outDir string) (string, error) {
	if b, err := os.ReadFile(latest); err == nil {
		var rep audit.Report
		if err := json.Unmarshal(b, &rep); err == nil {
			if rep.Provenance != nil && rep.Provenance.RunID != "" {
				return rep.Provenance.RunID, nil
			}
			if !rep.StartedAt.IsZero() {
				return runIDFor(rep.StartedAt), nil
			}
		}
	}
	if stamp := latestStamp(outDir); stamp != "" {
		return stamp, nil
	}
	return "", fmt.Errorf("cannot determine run id: %s missing or unreadable and no audit-*.json under %s", latest, outDir)
}

// latestStamp finds the newest audit-<UTC>.json by modification time. It is
// only a fallback for latestRunID: mtimes can be restored from backups, so
// prefer the run id recorded inside latest.json.
func latestStamp(outDir string) string {
	ents, err := os.ReadDir(outDir)
	if err != nil {
		return ""
	}
	var best string
	var bestTime time.Time
	for _, e := range ents {
		name := e.Name()
		if !strings.HasPrefix(name, "audit-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		if fi.ModTime().After(bestTime) {
			bestTime = fi.ModTime()
			best = strings.TrimSuffix(strings.TrimPrefix(name, "audit-"), ".json")
		}
	}
	return best
}

// reviewRunMarker is the run id audit-review stamps on the first line of
// every report it assembles.
var reviewRunMarker = regexp.MustCompile(`(?m)^<!-- audit-run-id: (\S+) -->`)

// checkReviewRun refuses a report that names a different audit run, so an
// older kit's review is never filed under a newer run.
func checkReviewRun(report []byte, runID string) error {
	m := reviewRunMarker.FindSubmatch(report)
	if m != nil && string(m[1]) != runID {
		return fmt.Errorf("reviewer report is for run %s but the evidence is run %s; refusing to file it under the wrong audit", m[1], runID)
	}
	return nil
}

func fileReviewerReport(src, outDir, runID string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := checkReviewRun(b, runID); err != nil {
		return err
	}
	dst := filepath.Join(outDir, "reviewer-"+runID+".md")
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s already exists; refusing to overwrite an earlier review", dst)
	}
	return writePrivate(dst, b)
}

// writePrivate writes data to path with mode 0600 via a same-directory temp
// file and rename, so a planted symlink is replaced rather than followed and
// an existing file's mode is not kept.
func writePrivate(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".local-agent-audit-*")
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

// buildRevision reports the revision this binary was built from, read from
// the Go build info — never the live checkout's HEAD, which may have moved
// since the binary was built. Falls back to the module version for installs
// without VCS stamping.
func buildRevision() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var rev, modified string
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if rev != "" {
		if modified == "true" {
			return rev + "-dirty"
		}
		return rev
	}
	return bi.Main.Version
}

func auditctlVersion() string {
	out, err := exec.Command("auditctl", "--version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// summarizeRun reads latest.json back and prints skip/error counts loudly:
// --fail-on none means findings never fail the run, so a broken check must
// still be visible.
func summarizeRun(latest string, stderr io.Writer) {
	b, err := os.ReadFile(latest)
	if err != nil {
		return
	}
	var rep audit.Report
	if err := json.Unmarshal(b, &rep); err != nil {
		return
	}
	skipped, errored := 0, 0
	for _, r := range rep.Results {
		switch r.Status {
		case audit.StatusSkip:
			skipped++
		case audit.StatusError:
			errored++
		}
	}
	if skipped+errored > 0 {
		fmt.Fprintf(stderr, "local-agent-audit: WARNING: %d checks skipped, %d errored; see %s\n", skipped, errored, latest)
	}
}

func auditArgs(outDir, reposUnder, failOn, baseline string, reposUnderExists bool, provJSON string) []string {
	args := []string{"--out", outDir, "--fail-on", failOn, "--provenance", provJSON}
	if reposUnderExists {
		args = append(args, "--repos-under", reposUnder)
	}
	if baseline != "" {
		args = append(args, "--baseline", baseline)
	}
	return args
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func isFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}
