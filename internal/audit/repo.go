package audit

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

func repoChecks() []Check {
	return []Check{
		{"repo.secrets", "Credentials in tracked files", "repo", "", checkRepoSecrets},
		{"repo.history-secrets", "Credentials in git history", "repo", "", checkRepoHistory},
		{"repo.gitignore", "Secret-bearing files ignored", "repo", "", checkRepoGitignore},
		{"repo.permissions", "File modes in the working tree", "repo", "", checkRepoPermissions},
		{"repo.remotes", "Credentials in git remotes", "repo", "", checkRepoRemotes},
		{"repo.workflows", "GitHub Actions hardening", "repo", "", checkRepoWorkflows},
		{"repo.containers", "Dockerfile and compose hardening", "repo", "", checkRepoContainers},
		{"repo.dependencies", "Dependency vulnerability scan", "repo", "", checkRepoDependencies},
		{"repo.policy", "Security policy files", "repo", "", checkRepoPolicy},
	}
}

// trackedFiles lists the repository's tracked files, falling back to a
// filesystem walk when the directory is not a git work tree.
func (e *Env) trackedFiles() []string {
	var files []string
	if out, ok, err := e.cmdOut("git", "-C", e.Repo, "ls-files", "-z"); ok && err == nil {
		for _, f := range strings.Split(out, "\x00") {
			if f != "" {
				files = append(files, f)
			}
		}
		return files
	}
	walkFiles(e.Repo, 12, func(p string, _ fs.DirEntry) { files = append(files, rel(e.Repo, p)) })
	return files
}

// exampleFile matches fixtures and templates whose secrets are expected to be fake.
var exampleFile = regexp.MustCompile(`(?i)(\.example|\.sample|\.template|\.dist)$|(^|/)(testdata|fixtures?|__fixtures__|examples?)/|_test\.go$|\.test\.[jt]sx?$`)

func checkRepoSecrets(e *Env, r *Result) {
	files := e.trackedFiles()
	for _, f := range files {
		hits, err := scanFile(filepath.Join(e.Repo, f), e.Opts.MaxBytes)
		if err != nil || len(hits) == 0 {
			continue
		}
		sev := SevLow
		for _, h := range hits {
			if h.Sev.AtLeast(sev) {
				sev = h.Sev
			}
		}
		if exampleFile.MatchString(f) {
			sev = SevLow
		}
		r.add(sev, "Credential pattern in a tracked file", f,
			"rules "+ruleNames(hits)+" at line(s) "+lineList(hits),
			"rotate the credential if it is real, remove it, and load it from the environment")
	}
	r.evidence("scanned %d tracked files", len(files))
}

func checkRepoHistory(e *Env, r *Result) {
	if !exists(filepath.Join(e.Repo, ".git")) {
		r.skip("not a git repository")
		return
	}
	if out, _, _ := e.cmdOut("git", "-C", e.Repo, "rev-parse", "--is-shallow-repository"); out == "true" {
		r.evidence("shallow clone: only fetched history was scanned")
	}
	// Only added lines are scanned, so a secret deleted later still shows up.
	out, ok, err := e.cmdOut("git", "-C", e.Repo, "log", "--all", "-p", "--no-color", "--unified=0", "--format=commit %H", "-n", "2000")
	if !ok || err != nil {
		r.skip("git log failed")
		return
	}
	commit, file := "", ""
	type key struct{ rule, file string }
	seen := map[key]bool{}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	lines := 0
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "commit "):
			commit = strings.TrimPrefix(l, "commit ")
		case strings.HasPrefix(l, "+++ b/"):
			file = strings.TrimPrefix(l, "+++ b/")
		case strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++"):
			lines++
			for _, h := range scanSecrets(strings.NewReader(l[1:])) {
				k := key{h.Rule, file}
				if seen[k] {
					continue
				}
				seen[k] = true
				sev := h.Sev
				if exampleFile.MatchString(file) {
					sev = SevLow
				}
				short := commit
				if len(short) > 12 {
					short = short[:12]
				}
				r.add(sev, "Credential pattern in git history", file+"@"+short,
					"rule "+h.Rule+" in an added line",
					"rotate the credential; purge it with git filter-repo only if the repo is private and every clone can be re-cloned")
			}
		}
	}
	r.evidence("scanned %d added lines across the last 2000 commits", lines)
}

// depScanTimeout bounds dependency scanners, which download advisory data.
const depScanTimeout = 5 * time.Minute

var mustIgnore = []string{".env", "*.pem", "*.key", "id_rsa", "id_ed25519", "*.p12", "credentials.json"}

func checkRepoGitignore(e *Env, r *Result) {
	if !have("git") {
		r.skip("git not installed")
		return
	}
	var missing []string
	for _, pat := range mustIgnore {
		probe := strings.ReplaceAll(pat, "*", "audit-probe")
		if _, _, err := e.cmdOut("git", "-C", e.Repo, "check-ignore", "-q", "--no-index", probe); err != nil {
			missing = append(missing, pat)
		}
	}
	if len(missing) > 0 {
		sev := SevLow
		for _, pat := range missing {
			if pat == ".env" {
				sev = SevMedium
				break
			}
		}
		r.add(sev, "Secret-bearing file names are not ignored", ".gitignore",
			"not ignored: "+strings.Join(missing, " "),
			"add these patterns to .gitignore")
	}
	for _, f := range e.trackedFiles() {
		base := filepath.Base(f)
		if (base == ".env" || strings.HasPrefix(base, ".env.") && !exampleFile.MatchString(base)) ||
			strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || base == "id_rsa" || base == "id_ed25519" {
			r.add(SevHigh, "Secret-bearing file is tracked", f, "file type normally holds credentials",
				"git rm --cached -- "+shq(f)+" and add it to .gitignore")
		}
	}
}

func checkRepoPermissions(e *Env, r *Result) {
	n := 0
	for _, f := range e.trackedFiles() {
		fi, err := os.Lstat(filepath.Join(e.Repo, f))
		if err != nil {
			continue
		}
		n++
		m := fi.Mode()
		if worldWritable(m) && m&fs.ModeSymlink == 0 {
			r.add(SevMedium, "World-writable file in the work tree", f, fmt.Sprintf("mode %04o", m.Perm()), "chmod o-w -- "+shq(f))
		}
		if m&(fs.ModeSetuid|fs.ModeSetgid) != 0 {
			r.add(SevHigh, "setuid/setgid file in the work tree", f, m.String(), "chmod ug-s -- "+shq(f))
		}
	}
	r.evidence("checked modes of %d tracked files", n)
}

var credURL = regexp.MustCompile(`://[^/\s@]+:[^/\s@]+@|://[^/\s@]{20,}@`)

func checkRepoRemotes(e *Env, r *Result) {
	out, ok, err := e.cmdOut("git", "-C", e.Repo, "remote", "-v")
	if !ok || err != nil {
		r.skip("not a git repository")
		return
	}
	for _, l := range nonEmptyLines(out) {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		if credURL.MatchString(f[1]) {
			r.add(SevCritical, "Git remote URL embeds a credential", f[0],
				"the remote URL carries a user:token pair, stored in plaintext in .git/config",
				"git remote set-url "+f[0]+" <url without credentials> and use a credential helper; rotate the token")
		} else {
			r.evidence("remote %s %s", f[0], f[1])
		}
	}
	cfg := readSmall(filepath.Join(e.Repo, ".git", "config"))
	if strings.Contains(cfg, "extraheader") && strings.Contains(strings.ToLower(cfg), "authorization") {
		r.add(SevHigh, "Git config stores an Authorization header", ".git/config",
			"http.extraheader carries a token", "git config --unset-all http.<url>.extraheader")
	}
}

var (
	usesRe      = regexp.MustCompile(`^\s*-?\s*uses:\s*([^@\s]+)@([^\s#]+)`)
	shaRe       = regexp.MustCompile(`^[0-9a-f]{40}$`)
	injectionRe = regexp.MustCompile(`\$\{\{\s*github\.(event\.(issue|pull_request|comment|review|head_commit|commits|pages)\b[^}]*|head_ref)\s*\}\}`)
)

func checkRepoWorkflows(e *Env, r *Result) {
	dir := filepath.Join(e.Repo, ".github", "workflows")
	ents, err := os.ReadDir(dir)
	if err != nil {
		r.skip("no .github/workflows")
		return
	}
	for _, d := range ents {
		if !strings.HasSuffix(d.Name(), ".yml") && !strings.HasSuffix(d.Name(), ".yaml") {
			continue
		}
		rp := ".github/workflows/" + d.Name()
		body := readSmall(filepath.Join(dir, d.Name()))
		unpinned := 0
		for i, l := range strings.Split(body, "\n") {
			if m := usesRe.FindStringSubmatch(l); m != nil && !strings.HasPrefix(m[1], "./") && !shaRe.MatchString(m[2]) {
				if strings.HasPrefix(m[1], "actions/") || strings.HasPrefix(m[1], "github/") {
					unpinned++
				} else {
					r.add(SevMedium, "Third-party action pinned to a mutable ref, not a SHA", fmt.Sprintf("%s:%d", rp, i+1),
						snippet(m[1]+"@"+m[2]), "pin to the full commit SHA (keep the tag in a comment)")
				}
			}
			if injectionRe.MatchString(l) {
				r.add(SevHigh, "Untrusted event data interpolated into a workflow", fmt.Sprintf("%s:%d", rp, i+1),
					snippet(l), "pass the value through env: and quote it in the script")
			}
		}
		if unpinned > 0 {
			r.add(SevLow, "First-party actions pinned to a mutable ref", rp,
				fmt.Sprintf("%d actions/* or github/* reference(s) use a tag", unpinned),
				"pin to SHAs and let Dependabot keep them current")
		}
		if strings.Contains(body, "pull_request_target") {
			r.add(SevHigh, "Workflow uses pull_request_target", rp,
				"runs with repository secrets on code from forks",
				"use pull_request, or never check out the PR head in this workflow")
		}
		if !regexp.MustCompile(`(?m)^permissions:`).MatchString(body) {
			r.add(SevLow, "Workflow does not restrict GITHUB_TOKEN permissions", rp,
				"no top-level permissions: block, so the token gets the repository default",
				"add `permissions: contents: read` at the top level")
		}
		r.evidence("%s checked", rp)
	}
}

func checkRepoContainers(e *Env, r *Result) {
	n := 0
	for _, f := range e.trackedFiles() {
		base := filepath.Base(f)
		if base != "Dockerfile" && !strings.HasPrefix(base, "Dockerfile.") && !strings.HasPrefix(base, "Containerfile") {
			continue
		}
		n++
		body := readSmall(filepath.Join(e.Repo, f))
		hasUser := false
		for i, l := range strings.Split(body, "\n") {
			t := strings.TrimSpace(l)
			up := strings.ToUpper(t)
			switch {
			case strings.HasPrefix(up, "USER ") && !strings.HasSuffix(up, " ROOT") && !strings.HasSuffix(up, " 0"):
				hasUser = true
			case strings.HasPrefix(up, "FROM ") && (strings.HasSuffix(t, ":latest") || !strings.Contains(strings.Fields(t)[1], ":") && !strings.Contains(t, "@sha256") && strings.Fields(t)[1] != "scratch"):
				r.add(SevMedium, "Base image is not pinned", fmt.Sprintf("%s:%d", f, i+1), snippet(t), "pin to an exact version or digest")
			case (strings.Contains(t, "curl") || strings.Contains(t, "wget")) && strings.Contains(t, "| sh") || strings.Contains(t, "| bash"):
				r.add(SevMedium, "Remote script piped to a shell at build time", fmt.Sprintf("%s:%d", f, i+1), snippet(t), "download, verify a checksum, then execute")
			case strings.HasPrefix(up, "ARG ") || strings.HasPrefix(up, "ENV "):
				if regexp.MustCompile(`(?i)(password|secret|token|api_?key)`).MatchString(t) && strings.Contains(t, "=") {
					r.add(SevMedium, "Secret passed through ARG/ENV", fmt.Sprintf("%s:%d", f, i+1), "build args and env are stored in the image metadata", "use RUN --mount=type=secret")
				}
			}
		}
		if !hasUser {
			r.add(SevMedium, "Container runs as root", f, "no non-root USER directive", "add a USER with a fixed non-zero uid")
		}
	}
	if n == 0 {
		r.skip("no Dockerfile or Containerfile tracked")
	}
}

// depProjects returns the directories (relative to the repo) holding a
// manifest of kind name, from the tracked files, skipping vendored trees.
func (e *Env) depProjects(name string) []string {
	var dirs []string
	for _, f := range e.trackedFiles() {
		if filepath.Base(f) != name || strings.Contains("/"+f, "/vendor/") || strings.Contains("/"+f, "/node_modules/") || strings.Contains("/"+f, "/testdata/") {
			continue
		}
		dirs = append(dirs, filepath.Dir(f))
	}
	sort.Strings(dirs)
	return dirs
}

func checkRepoDependencies(e *Env, r *Result) {
	idScan := func(re string, sev Severity, out string, err error) ([]advisory, string, error) {
		var advs []advisory
		for _, id := range uniq(regexp.MustCompile(re).FindAllString(out, -1)) {
			advs = append(advs, advisory{id, sev})
		}
		if len(advs) > 0 {
			err = nil // scanners exit nonzero when they find vulnerabilities
		}
		return advs, firstLine(out), err
	}
	scanners := []struct {
		manifest, tool, install string
		run                     func(dir string) (advs []advisory, detail string, err error)
	}{
		{"go.mod", "govulncheck", "go install golang.org/x/vuln/cmd/govulncheck@v1.11.0", func(dir string) ([]advisory, string, error) {
			out, _, err := e.cmdOutT(depScanTimeout, "govulncheck", "-C", dir, "./...")
			return idScan(`GO-\d{4}-\d+`, SevHigh, out, err)
		}},
		{"Cargo.lock", "cargo-audit", "cargo install cargo-audit", func(dir string) ([]advisory, string, error) {
			out, _, err := e.cmdOutT(depScanTimeout, "cargo-audit", "audit", "--file", filepath.Join(dir, "Cargo.lock"))
			return idScan(`RUSTSEC-\d{4}-\d+`, SevHigh, out, err)
		}},
		{"package-lock.json", "npm", "install Node.js", func(dir string) ([]advisory, string, error) {
			out, _, err := e.cmdStdoutT(depScanTimeout, "npm", "audit", "--prefix", dir, "--omit=dev", "--json")
			advs, perr := parseNpmAudit([]byte(out))
			if perr != nil {
				return nil, firstLine(out), errors.Join(err, perr)
			}
			return advs, "", nil // npm audit exits nonzero when it finds vulnerabilities
		}},
	}
	projects, ran := 0, 0
	for _, sc := range scanners {
		for _, rel := range e.depProjects(sc.manifest) {
			projects++
			loc := filepath.Join(rel, sc.manifest)
			if !have(sc.tool) {
				r.add(SevLow, "Dependency scan not run: "+sc.tool+" is not installed", loc,
					"this project's dependencies were not checked for known vulnerabilities", sc.install)
				continue
			}
			advs, detail, err := sc.run(filepath.Join(e.Repo, rel))
			if err != nil {
				r.add(SevLow, "Dependency scan failed", loc, sc.tool+": "+snippet(detail), "run "+sc.tool+" by hand in "+shq(rel))
				continue
			}
			ran++
			r.evidence("%s %s: %d advisory(ies)", sc.tool, loc, len(advs))
			for _, a := range advs {
				// The advisory id is part of the location so a baseline diff tracks each one.
				r.add(a.sev, "Known vulnerability in a dependency", loc+"#"+a.id, sc.tool+": "+a.id, "upgrade the affected dependency and re-run "+sc.tool)
			}
		}
	}
	if projects == 0 {
		r.skip("no supported manifest (go.mod, Cargo.lock, package-lock.json)")
	}
}

type advisory struct {
	id  string
	sev Severity
}

// parseNpmAudit reads `npm audit --json` (v7+). Each package's `via` list
// holds advisory objects (with a registry source id) or names of other
// vulnerable packages; only the objects are advisories.
func parseNpmAudit(b []byte) ([]advisory, error) {
	var rep struct {
		Vulnerabilities map[string]struct {
			Via []json.RawMessage `json:"via"`
		} `json:"vulnerabilities"`
	}
	if err := json.Unmarshal(b, &rep); err != nil || rep.Vulnerabilities == nil {
		return nil, fmt.Errorf("npm audit did not return a JSON report")
	}
	sevs := map[string]Severity{"info": SevInfo, "low": SevLow, "moderate": SevMedium, "high": SevHigh, "critical": SevCritical}
	seen := map[string]bool{}
	var advs []advisory
	for pkg, v := range rep.Vulnerabilities {
		for _, raw := range v.Via {
			var a struct {
				Source   json.RawMessage `json:"source"`
				URL      string          `json:"url"`
				Severity string          `json:"severity"`
			}
			if json.Unmarshal(raw, &a) != nil {
				continue // a string: the advisory is reported on that package
			}
			id := pkg + "@" + strings.Trim(string(a.Source), `"`)
			if len(a.Source) == 0 {
				id = pkg + "@" + a.URL
			}
			if seen[id] {
				continue
			}
			seen[id] = true
			sev, ok := sevs[a.Severity]
			if !ok {
				sev = SevHigh
			}
			advs = append(advs, advisory{id, sev})
		}
	}
	sort.Slice(advs, func(i, j int) bool { return advs[i].id < advs[j].id })
	return advs, nil
}

func uniq(s []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func checkRepoPolicy(e *Env, r *Result) {
	if !exists(filepath.Join(e.Repo, "SECURITY.md")) && !exists(filepath.Join(e.Repo, ".github", "SECURITY.md")) {
		r.add(SevLow, "No SECURITY.md", "SECURITY.md", "no disclosure policy for the repository", "add SECURITY.md with a private reporting route")
	}
	if !exists(filepath.Join(e.Repo, ".github", "dependabot.yml")) && !exists(filepath.Join(e.Repo, "renovate.json")) {
		r.add(SevLow, "No automated dependency updates", ".github/dependabot.yml",
			"neither Dependabot nor Renovate is configured", "add .github/dependabot.yml for each ecosystem and github-actions")
	}
}
