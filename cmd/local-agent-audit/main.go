// local-agent-audit runs the standard read-only auditctl pass for the
// local-agent security audit: collector model collects evidence, a reviewer
// model reads it, and the operator runs the privileged checks by hand.
//
// Every run records provenance — pipeline kind, pinned model and seed, prompt
// template hash, nightforge revision and tool versions — into the auditctl
// report and a sibling provenance.json, so two runs can be compared for
// reproducibility. Model and prompt values come from flags or the
// SECURITY_AUDIT_* environment variables; nothing here chooses them.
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
	"runtime"
	"strings"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

const version = "0.2.0"

func main() {
	fs := flag.NewFlagSet("local-agent-audit", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	archiveReviewer := fs.String("archive-reviewer", "", "file a reviewer-model report into the latest run directory without re-running the audit")
	reviewerReport := fs.String("reviewer-report", "", "copy this reviewer-model report into the run directory after auditctl finishes")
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

// archiveReviewerReport files a reviewer report next to the latest run's
// evidence without re-running the audit: reviewer-<run-id>.md in the run
// directory, mode 0600.
func archiveReviewerReport(getenv func(string) string, stdout, stderr io.Writer, src string) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	outDir := envOr(getenv, "SECURITY_AUDIT_OUT", filepath.Join(home, "security-audit", "runs"))
	stamp := latestStamp(outDir)
	if stamp == "" {
		fmt.Fprintln(stderr, "local-agent-audit: no audit-*.json under", outDir)
		return 2
	}
	dst := filepath.Join(outDir, "reviewer-"+stamp+".md")
	b, err := os.ReadFile(src)
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", err)
		return 2
	}
	if err := os.WriteFile(dst, b, 0o600); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 1
	}
	fmt.Fprintf(stdout, "local-agent-audit: filed %s\n", dst)
	return 0
}

func run(getenv func(string) string, stdout, stderr io.Writer, getuid func() int) int {
	return runEnv(getenv, stdout, stderr, getuid, "", "", "", "", "", "", "")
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

	prov := buildProvenance(getenv, kind, model, modelSeed, promptFile, collector, reviewer)
	provJSON, err := json.Marshal(prov)
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: provenance:", err)
		return 2
	}
	provPath := filepath.Join(outDir, "provenance.pending.json")
	if err := os.WriteFile(provPath, append(provJSON, '\n'), 0o600); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}

	args := auditArgs(outDir, reposUnder, failOn, baseline, reposUnderExists, provPath)
	cmd := exec.Command("auditctl", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		os.Remove(provPath)
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 1
	}

	stamp := latestStamp(outDir)
	runID := stamp
	if runID == "" {
		runID = time.Now().UTC().Format("20060102T150405Z")
	}
	prov.RunID = runID
	prov.RepoRev = repoRev()
	prov.ToolVersion = auditctlVersion()
	finalProv, _ := json.MarshalIndent(prov, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "provenance.json"), append(finalProv, '\n'), 0o600); err != nil {
		fmt.Fprintln(stderr, "local-agent-audit: provenance.json:", err)
	}
	os.Remove(provPath)

	if reviewerReport != "" {
		if err := fileReviewerReport(reviewerReport, outDir, runID); err != nil {
			fmt.Fprintln(stderr, "local-agent-audit: reviewer report:", err)
			return 1
		}
	}

	summarizeRun(outDir, latest, stderr)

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

// buildProvenance assembles the run's provenance record from flags and
// SECURITY_AUDIT_* environment variables. PromptSHA is computed from
// --prompt-file when given so the exact template bytes are pinned.
func buildProvenance(getenv func(string) string, kind, model, modelSeed, promptFile, collector, reviewer string) *audit.Provenance {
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
		if b, err := os.ReadFile(p.PromptFile); err == nil {
			sum := sha256.Sum256(b)
			p.PromptSHA = hex.EncodeToString(sum[:])
		}
	}
	return p
}

// latestStamp finds the audit-<UTC>.json this run wrote, for naming the
// reviewer report copy.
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

func fileReviewerReport(src, outDir, runID string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	dst := filepath.Join(outDir, "reviewer-"+runID+".md")
	return writePrivate(dst, b)
}

// writePrivate writes data to path with mode 0600 via a same-directory temp
// file and rename, so an existing file's mode is not kept.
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

// repoRev returns the nightforge checkout revision when the wrapper runs from
// one, empty otherwise.
func repoRev() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(out))
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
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
func summarizeRun(outDir, latest string, stderr io.Writer) {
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
	_ = outDir
}

func auditArgs(outDir, reposUnder, failOn, baseline string, reposUnderExists bool, provPath string) []string {
	args := []string{"--out", outDir, "--fail-on", failOn, "--provenance", provPath}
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
