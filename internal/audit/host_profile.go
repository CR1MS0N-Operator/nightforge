package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// HostProfile describes the declarative NightForge Host Profile in system/profile.json.
type HostProfile struct {
	SchemaVersion     string              `json:"schema_version"`
	Profile           string              `json:"profile"`
	SysctlExpected    map[string]string   `json:"sysctl_expected"`
	SysctlNonBreakage map[string]string   `json:"sysctl_non_breakage"`
	UserDropins       []HostProfileDropin `json:"user_dropins"`
}

// HostProfileDropin declares a root-free user config drop-in expected under $HOME.
type HostProfileDropin struct {
	RelPath        string   `json:"rel_path"`
	Purpose        string   `json:"purpose"`
	RequiredTokens []string `json:"required_tokens"`
}

func locateHostProfile(e *Env) string {
	candidates := make([]string, 0, 4)
	if root := strings.TrimSpace(os.Getenv("NIGHTFORGE_ROOT")); root != "" {
		candidates = append(candidates, filepath.Join(root, "system", "profile.json"))
	}
	if e != nil {
		for _, repo := range e.Opts.Repos {
			candidates = append(candidates, filepath.Join(repo, "system", "profile.json"))
		}
	}
	if wd, err := os.Getwd(); err == nil {
		dir := wd
		for {
			candidates = append(candidates, filepath.Join(dir, "system", "profile.json"))
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func checkHostProfile(e *Env, r *Result) {
	profilePath := locateHostProfile(e)
	if profilePath == "" {
		r.evidence("system/profile.json not found in NIGHTFORGE_ROOT, --repos, or cwd ancestors; skipping declarative profile check")
		return
	}
	evaluateHostProfile(profilePath, "/proc/sys", e.Home, r)
}

func evaluateHostProfile(profilePath, procSysRoot, homeDir string, r *Result) {
	raw, err := os.ReadFile(profilePath)
	if err != nil {
		r.add(SevMedium, "Unable to read declarative Host Profile", profilePath, err.Error(), "Verify system/profile.json exists and is readable")
		return
	}
	var prof HostProfile
	if err := json.Unmarshal(raw, &prof); err != nil {
		r.add(SevMedium, "Malformed declarative Host Profile JSON", profilePath, err.Error(), "Fix JSON syntax in system/profile.json")
		return
	}
	r.evidence("loaded host profile %q (%s) from %s", prof.Profile, prof.SchemaVersion, profilePath)

	checkSysctlMap := func(values map[string]string, sev Severity, label string) {
		keys := make([]string, 0, len(values))
		for k := range values {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			want := strings.TrimSpace(values[k])
			sysPath := filepath.Join(procSysRoot, filepath.FromSlash(strings.ReplaceAll(k, ".", "/")))
			gotRaw, err := os.ReadFile(sysPath)
			if err != nil {
				r.evidence("%s (%s): unreadable (%v)", k, label, err)
				continue
			}
			got := strings.TrimSpace(string(gotRaw))
			r.evidence("%s=%s (want %s)", k, got, want)
			if got != want {
				r.add(sev, fmt.Sprintf("Host Profile %s sysctl drift: %s", label, k), k,
					fmt.Sprintf("live=%q, expected=%q", got, want),
					fmt.Sprintf("Check /etc/sysctl.d/ against system/omarchy-desktop-profile/ and apply %s=%s", k, want))
			}
		}
	}

	checkSysctlMap(prof.SysctlExpected, SevLow, "hardening")
	checkSysctlMap(prof.SysctlNonBreakage, SevMedium, "non-breakage")

	for _, d := range prof.UserDropins {
		target := filepath.Join(homeDir, filepath.FromSlash(d.RelPath))
		data, err := os.ReadFile(target)
		if err != nil {
			r.add(SevLow, "Host Profile user drop-in missing", d.RelPath,
				fmt.Sprintf("%s (%v)", d.Purpose, err),
				fmt.Sprintf("Install user drop-in to ~/%s from system/omarchy-desktop-profile/", d.RelPath))
			continue
		}
		content := string(data)
		var missing []string
		for _, tok := range d.RequiredTokens {
			if !strings.Contains(content, tok) {
				missing = append(missing, tok)
			}
		}
		if len(missing) > 0 {
			r.add(SevLow, "Host Profile user drop-in drift", d.RelPath,
				fmt.Sprintf("missing expected settings: %s", strings.Join(missing, ", ")),
				fmt.Sprintf("Sync ~/%s with system/omarchy-desktop-profile/", d.RelPath))
		} else {
			r.evidence("user drop-in %s: OK", d.RelPath)
		}
	}
}
