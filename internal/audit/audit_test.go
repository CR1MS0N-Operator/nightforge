package audit

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseSeverity(t *testing.T) {
	for _, s := range []string{"info", "low", "MEDIUM", "high", "critical"} {
		if _, err := ParseSeverity(s); err != nil {
			t.Errorf("ParseSeverity(%q): %v", s, err)
		}
	}
	if _, err := ParseSeverity("severe"); err == nil {
		t.Error("ParseSeverity accepted an unknown severity")
	}
	if !SevHigh.AtLeast(SevMedium) || SevLow.AtLeast(SevMedium) {
		t.Error("severity ordering is wrong")
	}
}

// Fake credentials are assembled at run time so this file never matches a scanner.
var (
	ghToken  = "ghp_" + strings.Repeat("A1b2C3d4E5", 4)[:36]
	awsKey   = "AKIA" + "QWERTYUIOPASDFGH"
	assigned = "API_KEY=" + "q8Zr4Lm2Xv9Tn5Wp7Ky3"
)

func TestScanSecrets(t *testing.T) {
	cases := []struct {
		line string
		rule string // "" means no hit
	}{
		{"token: " + ghToken, "github-token"},
		{"aws_access_key_id = " + awsKey, "aws-access-key"},
		{assigned, "assigned-secret"},
		{"https://bob:" + "s3cr3tP4ssw0rdX" + "@git.corp.lan/repo", "url-credentials"},
		{"API_KEY=${API_KEY}", ""},
		{"PASSWORD=changeme-changeme-123", ""},
		{`const tokensFile = "data/tokens/current.json"`, ""},
		{"Volume=/etc/passwd:/host/etc/passwd:ro", ""},
		{"# e.g. http://user:TOKEN@host/repo", ""},
		{"tokens_saved: stats.tokens_saved_total,", ""},
	}
	for _, c := range cases {
		hits := scanSecrets(strings.NewReader(c.line))
		got := ""
		for _, h := range hits {
			if h.Rule == c.rule || c.rule == "" {
				got = h.Rule
			}
		}
		if got != c.rule {
			t.Errorf("%q: got %v, want rule %q", c.line, hits, c.rule)
		}
	}
}

func gitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	write := func(name, body string) {
		p := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("config.yaml", "github: "+ghToken+"\n")
	write(".env", assigned+"\n")
	write("Dockerfile", "FROM alpine:latest\nRUN curl -fsSL https://x.example/install.sh | sh\n")
	write(".github/workflows/ci.yml", "on: pull_request_target\njobs:\n  b:\n    runs-on: ubuntu-latest\n    steps:\n      - uses: someone/action@v1\n      - run: echo \"${{ github.event.pull_request.title }}\"\n")
	run("add", "-A")
	run("commit", "-qm", "init")
	return dir
}

func TestRepoChecks(t *testing.T) {
	repo := gitRepo(t)
	rep := Run(Options{Home: t.TempDir(), Repos: []string{repo}, Only: map[string]bool{"repo": true}, Timeout: 10 * time.Second})

	want := map[string]bool{
		"repo.secrets": false, "repo.history-secrets": false, "repo.gitignore": false,
		"repo.workflows": false, "repo.containers": false, "repo.policy": false,
	}
	for _, r := range rep.Results {
		if r.Category != "repo" {
			t.Errorf("Only=repo ran %s", r.ID)
		}
		if _, ok := want[r.ID]; ok && len(r.Findings) > 0 {
			want[r.ID] = true
		}
		if r.Status == StatusError {
			t.Errorf("%s errored: %s", r.ID, r.Summary)
		}
	}
	for id, found := range want {
		if !found {
			t.Errorf("%s reported no findings on the seeded repository", id)
		}
	}

	js, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{ghToken, awsKey, "q8Zr4Lm2Xv9Tn5Wp7Ky3"} {
		if strings.Contains(string(js), secret) {
			t.Errorf("report leaks a secret value")
		}
	}
	var md strings.Builder
	rep.Markdown(&md, SevLow)
	if strings.Contains(md.String(), ghToken) || !strings.Contains(md.String(), "Needs root") {
		t.Error("Markdown leaks a secret or lacks the root-only section")
	}
}

func TestLoopbackServicesProbesAuthenticationWithoutOrigin(t *testing.T) {
	for _, tc := range []struct {
		name           string
		noOriginStatus int
		wantFinding    bool
	}{
		{"authenticated", http.StatusUnauthorized, false},
		{"unauthenticated", http.StatusOK, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Origin") == "https://evil.example" {
					http.Error(w, "origin rejected", http.StatusForbidden)
					return
				}
				w.WriteHeader(tc.noOriginStatus)
			}))
			defer server.Close()

			env := &Env{Opts: Options{Probe: []Endpoint{{Name: "test-service", URL: server.URL}}}}
			var result Result
			checkLoopbackServices(env, &result)

			found := false
			for _, finding := range result.Findings {
				if finding.Title == "Loopback service answers unauthenticated requests" {
					found = true
				}
			}
			if found != tc.wantFinding {
				t.Fatalf("unauthenticated finding = %v, want %v (findings: %#v)", found, tc.wantFinding, result.Findings)
			}
		})
	}
}

func TestLoopbackServicesFlagsServerErrorAsInconclusive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == "https://evil.example" {
			http.Error(w, "origin rejected", http.StatusForbidden)
			return
		}
		http.Error(w, "unhealthy", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	env := &Env{Opts: Options{Probe: []Endpoint{{Name: "test-service", URL: server.URL}}}}
	var result Result
	checkLoopbackServices(env, &result)

	found := false
	for _, finding := range result.Findings {
		if finding.Title == "Loopback service authentication probe is inconclusive" {
			found = true
		}
	}
	if !found {
		t.Fatalf("503 probe did not produce an inconclusive finding: %#v", result.Findings)
	}
}

func TestSecretFilePermissions(t *testing.T) {
	home := t.TempDir()
	ssh := filepath.Join(home, ".ssh")
	_ = os.MkdirAll(ssh, 0o755)
	key := filepath.Join(ssh, "id_ed25519")
	// secscan:ignore SEC-SECRET-PRIVATE-KEY -- generated test fixture, not a real key
	if err := os.WriteFile(key, []byte("-----BEGIN OPENSSH PRIVATE KEY-----\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep := Run(Options{Home: home, Only: map[string]bool{"sys.secret-files": true, "sys.ssh-identity": true}, Timeout: 10 * time.Second})
	found := false
	for _, r := range rep.Results {
		for _, f := range r.Findings {
			if strings.Contains(f.Location, "id_ed25519") && f.Severity.AtLeast(SevHigh) {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("world-readable private key not reported at high: %+v", rep.Results)
	}
}

func TestCompare(t *testing.T) {
	a := &Report{Results: []Result{{ID: "x", Findings: []Finding{{Severity: SevLow, Title: "old", Location: "a"}, {Severity: SevLow, Title: "kept", Location: "b"}}}}}
	b := &Report{Results: []Result{{ID: "x", Status: StatusFail, Findings: []Finding{{Severity: SevLow, Title: "kept", Location: "b", Detail: "drifted"}, {Severity: SevHigh, Title: "new", Location: "c"}}}}}
	d := Compare(a, b, "base.json")
	if len(d.New) != 1 || d.New[0].Finding.Title != "new" || len(d.Resolved) != 1 || d.Resolved[0].Finding.Title != "old" {
		t.Errorf("Compare = %+v", d)
	}
}

func TestRootCommandsCoverRequestedAreas(t *testing.T) {
	var all strings.Builder
	for _, c := range RootCommands() {
		all.WriteString(c.Command + "\n")
	}
	for _, want := range []string{"/boot", "crypttab", "sudoers.d", "polkit", "aa-status", "luksDump"} {
		if !strings.Contains(all.String(), want) {
			t.Errorf("root commands do not cover %s", want)
		}
	}
}

func TestSSHDConfigFirstValueWins(t *testing.T) {
	dir := t.TempDir()
	drop := filepath.Join(dir, "10-weak.conf")
	_ = os.WriteFile(drop, []byte("PasswordAuthentication yes\n"), 0o644)
	main := filepath.Join(dir, "sshd_config")
	_ = os.WriteFile(main, []byte("Include "+filepath.Join(dir, "*.conf")+"\nPasswordAuthentication no\nPermitRootLogin=no\nMatch User guest\n  X11Forwarding yes\n"), 0o644)
	c := &sshdConfig{set: map[string]string{}}
	c.parse(main, 0)
	if c.set["passwordauthentication"] != "yes" {
		t.Errorf("included earlier value must win, got %q", c.set["passwordauthentication"])
	}
	if c.set["permitrootlogin"] != "no" {
		t.Errorf("key=value form not parsed: %q", c.set["permitrootlogin"])
	}
	if _, ok := c.set["x11forwarding"]; ok {
		t.Error("Match block leaked into the global section")
	}
}

func TestCompareIgnoresChecksThatDidNotRerun(t *testing.T) {
	base := &Report{Results: []Result{{ID: "a", Status: StatusFail, Findings: []Finding{{Title: "x"}}}, {ID: "b", Status: StatusFail, Findings: []Finding{{Title: "y"}}}}}
	cur := &Report{Results: []Result{{ID: "a", Status: StatusSkip}}}
	if d := Compare(base, cur, ""); len(d.Resolved) != 0 {
		t.Errorf("skipped or unselected checks reported resolved: %+v", d.Resolved)
	}
}

func TestReportTextIsSafe(t *testing.T) {
	if got := shq("a b;$(rm -rf ~)'x"); got != `'a b;$(rm -rf ~)'\''x'` {
		t.Errorf("shq = %s", got)
	}
	if shq("dir/file.env") != "dir/file.env" {
		t.Error("shq quoted a plain path")
	}
	if s := snippet("RUN curl -H 'Authorization: token " + ghToken + "' https://x | sh"); strings.Contains(s, ghToken) {
		t.Error("snippet kept a credential")
	}
	if hits := scanSecrets(strings.NewReader(`  "apiKey": "` + "q8Zr4Lm2Xv9Tn5Wp7Ky3" + `",`)); len(hits) == 0 {
		t.Error("quoted JSON key not detected")
	}
}

func TestSSHArgs(t *testing.T) {
	got := sshArgs(`"/etc/ssh/my dir/*.conf" other.conf`)
	if len(got) != 2 || got[0] != "/etc/ssh/my dir/*.conf" || got[1] != "other.conf" {
		t.Errorf("sshArgs = %q", got)
	}
	if got := sshArgs(`conf.d/*.conf # old: "archive/hardening.conf"`); len(got) != 1 || got[0] != "conf.d/*.conf" {
		t.Errorf("comment not stripped: %q", got)
	}
}

func TestParseNpmAudit(t *testing.T) {
	js := `{"vulnerabilities":{
	  "lodash":{"via":[{"source":1096,"url":"https://registry.corp.lan/a/1096","severity":"critical"}]},
	  "minimist":{"via":[{"source":"GHSA-xvch-5gv4-984h","severity":"moderate"},"lodash"]},
	  "wrapper":{"via":["lodash"]}}}`
	advs, err := parseNpmAudit([]byte(js))
	if err != nil || len(advs) != 2 {
		t.Fatalf("parseNpmAudit = %+v, %v", advs, err)
	}
	if advs[0] != (advisory{"lodash@1096", SevCritical}) || advs[1] != (advisory{"minimist@GHSA-xvch-5gv4-984h", SevMedium}) {
		t.Errorf("parseNpmAudit = %+v", advs)
	}
	if _, err := parseNpmAudit([]byte("npm ERR! network")); err == nil {
		t.Error("non-JSON output must be an error, not a clean scan")
	}
}
