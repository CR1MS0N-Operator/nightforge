package audit

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Env is what a check sees: the options, the home being audited and, for
// repo checks, the repository root.
type Env struct {
	Opts Options
	Home string
	Repo string
}

// cmdOut runs a command without a shell and returns its combined output.
// ok is false when the binary is missing; err carries a non-zero exit.
func (e *Env) cmdOut(name string, args ...string) (out string, ok bool, err error) {
	return e.cmdOutT(e.Opts.Timeout, name, args...)
}

// cmdOutT is cmdOut with its own timeout, for slow scanners.
func (e *Env) cmdOutT(timeout time.Duration, name string, args ...string) (out string, ok bool, err error) {
	return e.run(timeout, true, name, args...)
}

// cmdStdoutT is cmdOutT without stderr, for tools whose stdout is a
// machine-readable report that diagnostics would corrupt.
func (e *Env) cmdStdoutT(timeout time.Duration, name string, args ...string) (out string, ok bool, err error) {
	return e.run(timeout, false, name, args...)
}

func (e *Env) run(timeout time.Duration, stderr bool, name string, args ...string) (out string, ok bool, err error) {
	if _, lerr := exec.LookPath(name); lerr != nil {
		return "", false, lerr
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	// Scanner commands may be shell wrappers or spawn helper children. Kill the
	// whole process group on timeout; otherwise a child inheriting stdout can
	// keep the pipe open and make CombinedOutput wait long after the scanner
	// itself was killed.
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error {
		if c.Process == nil {
			return nil
		}
		return syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
	c.Env = append(os.Environ(), "LC_ALL=C", "NO_COLOR=1")
	var b []byte
	if stderr {
		b, err = c.CombinedOutput()
	} else {
		b, err = c.Output()
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return strings.TrimSpace(string(b)), true, err
}

func (e *Env) homePath(p ...string) string { return filepath.Join(append([]string{e.Home}, p...)...) }

func have(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func readSmall(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	b, _ := io.ReadAll(io.LimitReader(f, 1<<20))
	return string(b)
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

// groupOrWorld reports whether a mode grants any group or other access.
func groupOrWorld(m fs.FileMode) bool { return m.Perm()&0o077 != 0 }

func worldWritable(m fs.FileMode) bool { return m.Perm()&0o002 != 0 }

func isBinary(b []byte) bool {
	n := len(b)
	if n > 8000 {
		n = 8000
	}
	return bytes.IndexByte(b[:n], 0) >= 0
}

// secretRule is a plaintext credential pattern. Matches are reported by
// rule name and location only; the matched text never leaves the process.
type secretRule struct {
	Name string
	Sev  Severity
	Re   *regexp.Regexp
}

var secretRules = []secretRule{
	{"private-key", SevCritical, regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH |PGP |ENCRYPTED )?PRIVATE KEY(?: BLOCK)?-----`)},
	{"aws-access-key", SevHigh, regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`)},
	{"github-token", SevHigh, regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})\b`)},
	{"gitlab-token", SevHigh, regexp.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}\b`)},
	{"slack-token", SevHigh, regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}\b`)},
	{"openai-key", SevHigh, regexp.MustCompile(`\bsk-(?:proj-|svcacct-)?[A-Za-z0-9_-]{32,}\b`)},
	{"anthropic-key", SevHigh, regexp.MustCompile(`\bsk-ant-[A-Za-z0-9_-]{32,}\b`)},
	{"google-api-key", SevHigh, regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`)},
	{"langfuse-key", SevHigh, regexp.MustCompile(`\b(?:sk|pk)-lf-[0-9a-f-]{30,}\b`)},
	{"stripe-key", SevHigh, regexp.MustCompile(`\b(?:sk|rk)_live_[0-9A-Za-z]{20,}\b`)},
	{"tailscale-key", SevHigh, regexp.MustCompile(`\btskey-[a-z]+-[A-Za-z0-9]{10,}-[A-Za-z0-9]{10,}\b`)},
	{"bitwarden-access-token", SevHigh, regexp.MustCompile(`\b0\.[0-9a-f-]{36}\.[A-Za-z0-9+/:=]{40,}`)},
	{"jwt", SevMedium, regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{"url-credentials", SevHigh, regexp.MustCompile(`\b[a-z][a-z0-9+.-]*://[^\s:/@"'<>]+:[^\s@/"'<>]{3,}@[^\s"'<>]+`)},
	{"assigned-secret", SevMedium, regexp.MustCompile(`(?i)\b[A-Z0-9_]*(?:SECRET|TOKEN|PASSWORD|PASSWD|API_?KEY|ACCESS_KEY)[A-Z0-9_]*["']?\s*[:=]\s*["']?[A-Za-z0-9+/_.~-]{16,}["']?`)},
}

// placeholder values that assigned-secret and url-credentials must ignore.
var placeholderRe = regexp.MustCompile(`(?i)\$\{|\$[A-Z_]|<[a-z_-]+>|changeme|example|placeholder|redacted|xxxx|your[_-]|dummy|\bfake|\btest`)

type secretHit struct {
	Rule string
	Sev  Severity
	Line int
}

// scanSecrets returns the secret rules matched in r, one hit per rule/line.
func scanSecrets(r io.Reader) []secretHit {
	var hits []secretHit
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	ln := 0
	for sc.Scan() {
		ln++
		line := sc.Text()
		for _, rule := range secretRules {
			m := rule.Re.FindString(line)
			if m == "" {
				continue
			}
			if (rule.Name == "assigned-secret" || rule.Name == "url-credentials") && placeholderRe.MatchString(m) {
				continue
			}
			if rule.Name == "assigned-secret" && !looksSecret(assignedValue(m)) {
				continue
			}
			if rule.Name == "url-credentials" && !looksSecret(urlPassword(m)) {
				continue
			}
			hits = append(hits, secretHit{rule.Name, rule.Sev, ln})
		}
	}
	return hits
}

// shq quotes s for a POSIX shell, so a path from a repository or home
// directory cannot inject commands into a remediation the operator pastes.
func shq(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./~+@%:,=") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// snippet returns a source line fit for a report: trimmed, cut to 160
// characters, and withheld entirely when it matches a credential rule.
func snippet(line string) string {
	t := strings.TrimSpace(line)
	if len(scanSecrets(strings.NewReader(t))) > 0 {
		return "(line withheld: it matches a credential pattern)"
	}
	if len(t) > 160 {
		t = t[:160] + "…"
	}
	return t
}

func assignedValue(m string) string {
	i := strings.IndexAny(m, ":=")
	return strings.Trim(strings.TrimSpace(m[i+1:]), `"'`)
}

func urlPassword(m string) string {
	rest := m[strings.Index(m, "://")+3:]
	at := strings.Index(rest, "@")
	_, pw, _ := strings.Cut(rest[:at], ":")
	return pw
}

// looksSecret rejects values that read as paths, identifiers or ALLCAPS
// placeholders: a credential mixes letters with digits and is not a path.
func looksSecret(v string) bool {
	if strings.HasPrefix(v, "/") || strings.HasPrefix(v, "./") || strings.HasPrefix(v, "~") {
		return false
	}
	var letter, digit bool
	for _, c := range v {
		switch {
		case c >= '0' && c <= '9':
			digit = true
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			letter = true
		}
	}
	return letter && digit && entropy(v) >= 3.0
}

// entropy is the Shannon entropy of s in bits per character.
func entropy(s string) float64 {
	if s == "" {
		return 0
	}
	n := map[rune]float64{}
	for _, c := range s {
		n[c]++
	}
	var h float64
	l := float64(len([]rune(s)))
	for _, c := range n {
		q := c / l
		h -= q * math.Log2(q)
	}
	return h
}

// scanFile applies scanSecrets to a regular text file no larger than max.
func scanFile(p string, max int64) ([]secretHit, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() || fi.Size() > max || fi.Size() == 0 {
		return nil, nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if isBinary(b) {
		return nil, nil
	}
	return scanSecrets(bytes.NewReader(b)), nil
}

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "target": true, ".cache": true,
	"__pycache__": true, ".venv": true, "venv": true, ".next": true, "dist": true, "build": true,
	".cargo": true, ".rustup": true, "go": true, ".npm": true, ".local/share/Trash": true,
}

// walkFiles calls fn for each regular file under root, at most depth levels
// deep, skipping dependency and cache trees. Unreadable entries are ignored.
func walkFiles(root string, depth int, fn func(path string, d fs.DirEntry)) {
	base := strings.Count(filepath.Clean(root), string(os.PathSeparator))
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != root && (skipDirs[d.Name()] || strings.Count(p, string(os.PathSeparator))-base >= depth) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() {
			fn(p, d)
		}
		return nil
	})
}

func rel(base, p string) string {
	if r, err := filepath.Rel(base, p); err == nil && !strings.HasPrefix(r, "..") {
		return r
	}
	return p
}
