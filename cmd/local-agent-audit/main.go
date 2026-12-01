// local-agent-audit runs the standard read-only auditctl pass for the
// local-agent security audit: collector model collects evidence, a reviewer
// model reads it, and the operator runs the privileged checks by hand.
package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: local-agent-audit")
		os.Exit(2)
	}
	os.Exit(run(os.Getenv, os.Stdout, os.Stderr, os.Getuid))
}

func run(getenv func(string) string, stdout, stderr io.Writer, getuid func() int) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 2
	}
	outDir := envOr(getenv, "SECURITY_AUDIT_OUT", filepath.Join(home, "security-audit", "runs"))
	reposUnder := envOr(getenv, "SECURITY_AUDIT_REPOS_UNDER", filepath.Join(home, "Projects"))
	failOn := envOr(getenv, "SECURITY_AUDIT_FAIL_ON", "none")

	if getuid() == 0 {
		fmt.Fprintln(stderr, "local-agent-audit: run as the operator's user, not root")
		return 2
	}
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

	args := auditArgs(outDir, reposUnder, failOn, baseline, reposUnderExists)
	cmd := exec.Command("auditctl", args...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return exit.ExitCode()
		}
		fmt.Fprintln(stderr, "local-agent-audit:", err)
		return 1
	}

	fmt.Fprintf(stdout, "local-agent-audit: report %s\n", filepath.Join(outDir, "latest.md"))
	fmt.Fprintf(stdout, "local-agent-audit: evidence %s\n", filepath.Join(outDir, "latest.json"))
	fmt.Fprintln(stdout, "local-agent-audit: hand the read-only Needs root commands to the operator; do not run the LUKS header backup unless separately approved")
	return 0
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}

func auditArgs(outDir, reposUnder, failOn, baseline string, reposUnderExists bool) []string {
	args := []string{"--out", outDir, "--fail-on", failOn}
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
