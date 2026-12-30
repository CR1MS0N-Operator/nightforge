package audit

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

// Endpoint is a loopback service the probe check inspects.
type Endpoint struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// DefaultEndpoints are the optional local loopback services checked by auditctl.
// Override with --probe.
var DefaultEndpoints = []Endpoint{
	{"langfuse", "http://127.0.0.1:50598/"},
	{"prometheus", "http://127.0.0.1:31745/"},
	{"grafana", "http://127.0.0.1:31746/"},
	{"node-exporter", "http://127.0.0.1:31750/metrics"},
}

func systemChecks() []Check {
	return []Check{
		{"sys.secret-files", "Secret-bearing files and their permissions", "system", "S1,S2,S8,S9", checkSecretFiles},
		{"sys.token-sweep", "Plaintext tokens in the home directory", "system", "S8", checkTokenSweep},
		{"sys.agent-config", "Agent and MCP configuration permissions", "system", "S9", checkAgentConfig},
		{"sys.ssh-identity", "SSH keys, agent and known hosts", "system", "", checkSSHIdentity},
		{"sys.sshd", "sshd configuration and service state", "system", "S5", checkSSHD},
		{"sys.firewall", "Firewall rules (ufw/nftables/iptables)", "system", "S5", checkFirewall},
		{"sys.shell-history", "Shell history files and hygiene", "system", "", checkShellHistory},
		{"sys.keyring", "Credential keyring state", "system", "", checkKeyring},
		{"sys.loopback-services", "Auth and CORS on loopback services", "system", "", checkLoopbackServices},
		{"sys.container-stack", "Container stack defaults and resource limits", "system", "", checkContainerStack},
		{"sys.cpu-mitigations", "CPU vulnerability mitigations", "system", "", checkCPUMitigations},
		{"sys.firmware", "Firmware (fwupd) state", "system", "", checkFirmware},
		{"sys.kernel-cmdline", "Kernel command line hardening", "system", "", checkKernelCmdline},
		{"sys.sysctl", "Kernel sysctl hardening", "system", "", checkSysctl},
		{"sys.host-profile", "Declarative NightForge Host Profile drift (system/profile.json)", "system", "", checkHostProfile},
		{"sys.security-tooling", "Host security tooling (AppArmor, auditd, ...)", "system", "", checkSecurityTooling},
		{"sys.package-updates", "Pending package and vulnerability updates", "system", "", checkPackageUpdates},
	}
}

// ---------------------------------------------------------------- secrets

// secretPaths are files and directories that hold credentials when present.
// mode is the tightest mode that is acceptable for a file.
var secretPaths = []struct {
	rel  string
	mode fs.FileMode
}{
	{".netrc", 0o600}, {".pgpass", 0o600}, {".my.cnf", 0o600},
	{".aws/credentials", 0o600}, {".aws/config", 0o600},
	{".docker/config.json", 0o600}, {".config/gh/hosts.yml", 0o600},
	{".git-credentials", 0o600}, {".npmrc", 0o600}, {".pypirc", 0o600},
	{".cargo/credentials.toml", 0o600}, {".config/rclone/rclone.conf", 0o600},
	{".config/tether/dashboard-token", 0o600},
	{".kube/config", 0o600}, {".config/bws/config", 0o600},
	{".config/op/config", 0o600}, {".gnupg", 0o700}, {".ssh", 0o700},
	{".password-store", 0o700}, {".local/share/keyrings", 0o700},
}

func checkSecretFiles(e *Env, r *Result) {
	for _, sp := range secretPaths {
		p := e.homePath(sp.rel)
		fi, err := os.Lstat(p)
		if err != nil {
			continue
		}
		r.evidence("%s mode=%04o", sp.rel, fi.Mode().Perm())
		if fi.Mode().Perm()&^sp.mode != 0 {
			sev := SevMedium
			if groupOrWorld(fi.Mode()) {
				sev = SevHigh
			}
			r.add(sev, "Credential path is more permissive than required", sp.rel,
				fmt.Sprintf("mode %04o, expected %04o or tighter", fi.Mode().Perm(), sp.mode),
				fmt.Sprintf("chmod %04o %s", sp.mode, shq(p)))
		}
	}
	// .env style files anywhere in the config tree.
	envRe := regexp.MustCompile(`(^|\.)env(\..+)?$|\.env$|^credentials?$|^secrets?\.(json|ya?ml|toml)$`)
	for _, dir := range []string{e.Home, e.homePath(".config")} {
		walkFiles(dir, 4, func(p string, d fs.DirEntry) {
			if !envRe.MatchString(d.Name()) || exampleFile.MatchString(d.Name()) {
				return
			}
			fi, err := d.Info()
			if err != nil {
				return
			}
			hits, _ := scanFile(p, e.Opts.MaxBytes)
			if groupOrWorld(fi.Mode()) && len(hits) > 0 {
				r.add(SevHigh, "Secret-bearing file is group/world readable", rel(e.Home, p),
					fmt.Sprintf("mode %04o, matched %s", fi.Mode().Perm(), ruleNames(hits)),
					"chmod 600 "+shq(p))
			} else if groupOrWorld(fi.Mode()) {
				r.add(SevLow, "Environment file is group/world readable", rel(e.Home, p),
					fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 600 "+shq(p))
			}
		})
	}
	if len(r.Evidence) == 0 {
		r.evidence("no known credential paths present under %s", e.Home)
	}
}

func ruleNames(hits []secretHit) string {
	seen := map[string]bool{}
	var out []string
	for _, h := range hits {
		if !seen[h.Rule] {
			seen[h.Rule] = true
			out = append(out, h.Rule)
		}
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// sweepRoots are the home subtrees the plaintext token sweep reads.
var sweepRoots = []string{".config", ".local/share", ".claude", ".codex", ".cursor", ".agents", ".gnupg", "Documents", "bin", "scripts"}

func checkTokenSweep(e *Env, r *Result) {
	files, matched := 0, 0
	roots := append([]string{e.Home}, func() (p []string) {
		for _, s := range sweepRoots {
			p = append(p, e.homePath(s))
		}
		return
	}()...)
	seen := map[string]bool{}
	for i, root := range roots {
		depth := 1 // the home directory itself is not walked deeply; its subtrees are
		if i > 0 {
			depth = 5
		}
		walkFiles(root, depth, func(p string, d fs.DirEntry) {
			if seen[p] {
				return
			}
			seen[p] = true
			files++
			hits, err := scanFile(p, e.Opts.MaxBytes)
			if err != nil || len(hits) == 0 {
				return
			}
			matched++
			fi, _ := d.Info()
			sev := SevMedium
			for _, h := range hits {
				if h.Sev.AtLeast(sev) {
					sev = h.Sev
				}
			}
			if fi != nil && groupOrWorld(fi.Mode()) && sev.AtLeast(SevHigh) {
				sev = SevCritical
			}
			r.add(sev, "Plaintext credential material in the home directory", rel(e.Home, p),
				fmt.Sprintf("rules %s at line(s) %s", ruleNames(hits), lineList(hits)),
				"move the value into the secret store (bws/keyring) and reference it by environment variable")
		})
	}
	r.evidence("scanned %d files, %d matched", files, matched)
}

func lineList(hits []secretHit) string {
	var ls []string
	seen := map[int]bool{}
	for _, h := range hits {
		if !seen[h.Line] && len(ls) < 10 {
			seen[h.Line] = true
			ls = append(ls, fmt.Sprint(h.Line))
		}
	}
	return strings.Join(ls, ",")
}

// agentConfigs are the agent/MCP configuration files that routinely hold
// provider keys.
var agentConfigs = []string{
	".claude.json", ".claude/settings.json", ".claude/settings.local.json",
	".codex/config.toml", ".codex/auth.json", ".cursor/mcp.json", ".config/mcp/config.json",
	".config/Claude/claude_desktop_config.json", ".config/gemini/settings.json",
	".config/opencode/config.json", ".agents/mcp.json", ".config/devin/config.json",
}

func checkAgentConfig(e *Env, r *Result) {
	found := 0
	for _, rp := range agentConfigs {
		p := e.homePath(rp)
		fi, err := os.Lstat(p)
		if err != nil {
			continue
		}
		found++
		hits, _ := scanFile(p, e.Opts.MaxBytes)
		r.evidence("%s mode=%04o secrets=%d", rp, fi.Mode().Perm(), len(hits))
		if groupOrWorld(fi.Mode()) {
			sev := SevMedium
			if len(hits) > 0 {
				sev = SevHigh
			}
			r.add(sev, "Agent configuration is group/world readable", rp,
				fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 600 "+shq(p))
		}
		if len(hits) > 0 {
			r.add(SevHigh, "Agent configuration holds a plaintext credential", rp,
				"rules "+ruleNames(hits)+" at line(s) "+lineList(hits),
				"replace the literal with an environment-variable reference resolved from the secret store")
		}
	}
	if found == 0 {
		r.skip("no agent or MCP configuration files found")
	}
}

// ------------------------------------------------------------------- ssh

func checkSSHIdentity(e *Env, r *Result) {
	dir := e.homePath(".ssh")
	if !exists(dir) {
		r.skip("no ~/.ssh directory")
		return
	}
	ents, _ := os.ReadDir(dir)
	for _, d := range ents {
		p := filepath.Join(dir, d.Name())
		fi, err := d.Info()
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		body := readSmall(p)
		isPriv := strings.Contains(body, "PRIVATE KEY")
		r.evidence("%s mode=%04o private=%v", d.Name(), fi.Mode().Perm(), isPriv)
		switch {
		case isPriv && fi.Mode().Perm()&0o177 != 0:
			r.add(SevHigh, "Private key is readable beyond the owner", ".ssh/"+d.Name(),
				fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 600 "+shq(p))
		case !isPriv && worldWritable(fi.Mode()):
			r.add(SevMedium, "SSH file is world writable", ".ssh/"+d.Name(),
				fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 644 "+shq(p))
		}
		if isPriv && !strings.Contains(body, "ENCRYPTED") && !strings.Contains(body, "bcrypt") {
			// OpenSSH keys store the KDF name in the base64 body; "none" means no passphrase.
			if strings.Contains(body, "BEGIN OPENSSH PRIVATE KEY") && strings.Contains(body, "b3BlbnNzaC1rZXktdjEAAAAABG5vbmU") {
				r.add(SevHigh, "Private key has no passphrase", ".ssh/"+d.Name(),
					"OpenSSH key with KDF \"none\"",
					"ssh-keygen -p -f "+p+" (set a passphrase; the agent keeps it unlocked for the session)")
			}
		}
		if d.Name() == "known_hosts" && body != "" && !strings.HasPrefix(body, "|1|") {
			r.add(SevLow, "known_hosts is not hashed", ".ssh/known_hosts",
				"host names are stored in the clear",
				"set HashKnownHosts yes in ~/.ssh/config and run ssh-keygen -H")
		}
		if d.Name() == "authorized_keys" {
			n := 0
			for _, l := range strings.Split(body, "\n") {
				if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "#") {
					n++
				}
			}
			r.add(SevMedium, "authorized_keys grants inbound SSH access", ".ssh/authorized_keys",
				fmt.Sprintf("%d key(s) accepted for this account", n),
				"remove keys you do not recognise; restrict with from=\"<tailnet-ip>\" options")
		}
	}
	if sock := os.Getenv("SSH_AUTH_SOCK"); sock != "" {
		r.evidence("SSH_AUTH_SOCK=%s", sock)
		if out, ok, err := e.cmdOut("ssh-add", "-l"); ok && err == nil {
			r.evidence("ssh-add -l: %d identity line(s) loaded", len(strings.Split(out, "\n")))
		}
	} else {
		r.evidence("no ssh-agent in this environment")
	}
}

var sshdDirectives = map[string]struct {
	want string
	sev  Severity
	fix  string
}{
	"permitrootlogin":                 {"no", SevHigh, "PermitRootLogin no"},
	"passwordauthentication":          {"no", SevHigh, "PasswordAuthentication no"},
	"kbdinteractiveauthentication":    {"no", SevMedium, "KbdInteractiveAuthentication no"},
	"challengeresponseauthentication": {"no", SevMedium, "ChallengeResponseAuthentication no"},
	"permitemptypasswords":            {"no", SevCritical, "PermitEmptyPasswords no"},
	"x11forwarding":                   {"no", SevLow, "X11Forwarding no"},
	"allowtcpforwarding":              {"no", SevLow, "AllowTcpForwarding no"},
	"permittunnel":                    {"no", SevLow, "PermitTunnel no"},
	"pubkeyauthentication":            {"yes", SevMedium, "PubkeyAuthentication yes"},
}

// sshdConfig resolves sshd_config the way sshd does for the global
// section: the first value of a directive wins, Include is expanded at its
// position (relative paths under /etc/ssh), and Match blocks are ignored
// because they apply only to the connections they match.
type sshdConfig struct {
	set   map[string]string
	files []string
}

func (c *sshdConfig) parse(path string, depth int) {
	if depth > 8 {
		return
	}
	body := readSmall(path)
	if body == "" {
		return
	}
	c.files = append(c.files, path)
	for _, l := range strings.Split(body, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		k, v, ok := strings.Cut(strings.Join(strings.Fields(strings.Replace(l, "=", " ", 1)), " "), " ")
		if !ok {
			continue
		}
		k = strings.ToLower(k)
		switch k {
		case "match":
			return // everything after Match up to EOF belongs to that block
		case "include":
			for _, pat := range sshArgs(v) {
				if !filepath.IsAbs(pat) {
					pat = filepath.Join("/etc/ssh", pat)
				}
				matches, _ := filepath.Glob(pat)
				sort.Strings(matches)
				for _, m := range matches {
					c.parse(m, depth+1)
				}
			}
			continue
		}
		if _, seen := c.set[k]; !seen {
			c.set[k] = strings.ToLower(strings.TrimSpace(v))
		}
	}
}

// sshArgs splits an sshd_config argument list the way sshd does: on
// whitespace, with double quotes grouping an argument and then removed.
func sshArgs(v string) []string {
	var args []string
	var cur strings.Builder
	inQ, have := false, false
	for _, c := range v {
		switch {
		case c == '#' && !inQ && !have:
			return args // sshd stops at a comment on a token boundary
		case c == '"':
			inQ, have = !inQ, true
		case (c == ' ' || c == '\t') && !inQ:
			if have {
				args = append(args, cur.String())
				cur.Reset()
				have = false
			}
		default:
			cur.WriteRune(c)
			have = true
		}
	}
	if have {
		args = append(args, cur.String())
	}
	return args
}

func checkSSHD(e *Env, r *Result) {
	cfg := &sshdConfig{set: map[string]string{}}
	cfg.parse("/etc/ssh/sshd_config", 0)
	set, read := cfg.set, len(cfg.files)
	for _, f := range cfg.files {
		r.evidence("read %s", f)
	}
	if read == 0 {
		r.skip("no readable sshd_config (openssh server not installed, or /etc/ssh unreadable)")
		return
	}
	for k, want := range sshdDirectives {
		got, ok := set[k]
		if !ok {
			r.add(SevLow, "sshd directive left at its default", k,
				"not set in sshd_config or sshd_config.d",
				"set "+want.fix+" explicitly")
			continue
		}
		r.evidence("%s %s", k, got)
		if got != want.want {
			r.add(want.sev, "sshd directive weakens authentication", k,
				fmt.Sprintf("%s = %s, want %s", k, got, want.want), "set "+want.fix)
		}
	}
	if _, ok := set["listenaddress"]; !ok {
		r.add(SevMedium, "sshd listens on every interface", "listenaddress",
			"no ListenAddress set",
			"bind sshd to the tailnet address only: ListenAddress <tailscale-ip>")
	}
	if _, ok := set["allowusers"]; !ok {
		if _, ok := set["allowgroups"]; !ok {
			r.add(SevMedium, "sshd accepts any local account", "allowusers",
				"neither AllowUsers nor AllowGroups is set", "set AllowUsers <operator>")
		}
	}
	// Service state and, when it is failing, the reason systemd recorded.
	if out, ok, _ := e.cmdOut("systemctl", "show", "sshd", "--no-pager",
		"--property=LoadState,UnitFileState,ActiveState,SubState,Result,ExecMainStatus,StatusText"); ok && out != "" {
		r.evidence("systemctl show sshd: %s", strings.ReplaceAll(out, "\n", " "))
		props := map[string]string{}
		for _, l := range strings.Split(out, "\n") {
			if k, v, ok := strings.Cut(l, "="); ok {
				props[k] = v
			}
		}
		if props["ActiveState"] == "failed" || props["Result"] == "exit-code" {
			detail := "systemd Result=" + props["Result"]
			if props["StatusText"] != "" {
				detail += "; " + props["StatusText"]
			}
			if out, ok, _ := e.cmdOut("journalctl", "-u", "sshd", "-n", "20", "--no-pager"); ok && out != "" {
				for _, l := range strings.Split(out, "\n") {
					if strings.Contains(strings.ToLower(l), "fatal") || strings.Contains(strings.ToLower(l), "error") {
						detail += "; " + strings.TrimSpace(l)
						break
					}
				}
			}
			r.add(SevHigh, "sshd is failing to start", "sshd.service", detail,
				"sudo sshd -t to validate the config, then sudo systemctl restart sshd")
		}
	}
}

func checkFirewall(e *Env, r *Result) {
	active := false
	if out, ok, err := e.cmdOut("ufw", "status", "verbose"); ok {
		switch {
		case err != nil && strings.Contains(strings.ToLower(out), "root"):
			r.evidence("ufw present; `ufw status` needs root (see root_commands)")
		case err != nil:
			r.evidence("ufw status failed: %s", firstLine(out))
		default:
			r.evidence("ufw status: %s", firstLine(out))
			if strings.Contains(out, "Status: active") {
				active = true
				allowAny := 0
				for _, l := range strings.Split(out, "\n") {
					if strings.Contains(l, "ALLOW IN") && strings.Contains(l, "Anywhere") {
						allowAny++
						r.add(SevMedium, "Firewall allows a port from anywhere", strings.TrimSpace(l),
							"rule accepts traffic from any source",
							"scope the rule to the tailnet interface: sudo ufw allow in on tailscale0 to any port <port>")
					}
				}
				r.evidence("ufw allow-from-anywhere rules: %d", allowAny)
			} else {
				r.add(SevHigh, "Firewall is installed but inactive", "ufw",
					"ufw reports Status: inactive", "sudo ufw default deny incoming && sudo ufw enable")
			}
		}
	}
	if out, ok, err := e.cmdOut("nft", "list", "ruleset"); ok && err == nil && strings.TrimSpace(out) != "" {
		active = true
		r.evidence("nftables ruleset: %d line(s)", len(strings.Split(out, "\n")))
		if !strings.Contains(out, "policy drop") {
			r.add(SevMedium, "nftables has no drop policy", "nft ruleset",
				"no chain declares `policy drop`", "set the input chain policy to drop and allow only what is needed")
		}
	}
	if !active && !have("ufw") && !have("nft") && !have("iptables") {
		r.add(SevHigh, "No firewall tooling installed", "host",
			"neither ufw, nft nor iptables is present", "install and enable ufw with a default-deny inbound policy")
	}
	if !active && len(r.Findings) == 0 {
		r.skip("firewall rules are not readable without root; run the firewall entry under Needs root")
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// --------------------------------------------------------------- history

var historyFiles = []string{".bash_history", ".zsh_history", ".local/share/fish/fish_history", ".local/share/zsh/history", ".python_history", ".node_repl_history", ".psql_history", ".lesshst"}

func checkShellHistory(e *Env, r *Result) {
	found := 0
	for _, rp := range historyFiles {
		p := e.homePath(rp)
		fi, err := os.Lstat(p)
		if err != nil {
			continue
		}
		found++
		hits, _ := scanFile(p, 16<<20)
		r.evidence("%s mode=%04o size=%d secrets=%d", rp, fi.Mode().Perm(), fi.Size(), len(hits))
		if groupOrWorld(fi.Mode()) {
			r.add(SevMedium, "Shell history is group/world readable", rp,
				fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 600 "+shq(p))
		}
		if len(hits) > 0 {
			r.add(SevHigh, "Shell history contains credential material", rp,
				"rules "+ruleNames(hits)+" at line(s) "+lineList(hits),
				"remove those lines, rotate the credential, and set HISTIGNORE/HISTCONTROL=ignorespace")
		}
	}
	if found == 0 {
		r.skip("no shell history files found")
		return
	}
	rcText := readSmall(e.homePath(".bashrc")) + readSmall(e.homePath(".zshrc")) + readSmall(e.homePath(".config/fish/config.fish"))
	if !strings.Contains(rcText, "HISTIGNORE") {
		r.add(SevLow, "No HISTIGNORE configured", "shell rc",
			"HISTIGNORE is not set in .bashrc/.zshrc",
			`export HISTIGNORE="*TOKEN*:*SECRET*:*PASSWORD*:*API_KEY*"`)
	}
	if !strings.Contains(rcText, "HISTCONTROL") {
		r.add(SevLow, "No HISTCONTROL configured", "shell rc",
			"HISTCONTROL is not set, so space-prefixed commands are still recorded",
			`export HISTCONTROL=ignorespace:erasedups`)
	}
}

func checkKeyring(e *Env, r *Result) {
	dir := e.homePath(".local/share/keyrings")
	ents, err := os.ReadDir(dir)
	if err != nil {
		if !have("secret-tool") && !exists(e.homePath(".config/kwalletrc")) {
			r.add(SevMedium, "No credential keyring in use", "keyring",
				"no ~/.local/share/keyrings, no secret-tool, no kwallet config",
				"install gnome-keyring (or keep using bws) so agents read secrets from a locked store instead of files")
			return
		}
		r.skip("no GNOME keyring directory; secret-tool or kwallet present")
		return
	}
	for _, d := range ents {
		fi, err := d.Info()
		if err != nil {
			continue
		}
		r.evidence("keyring %s mode=%04o", d.Name(), fi.Mode().Perm())
		if groupOrWorld(fi.Mode()) {
			r.add(SevHigh, "Keyring file is group/world readable", ".local/share/keyrings/"+d.Name(),
				fmt.Sprintf("mode %04o", fi.Mode().Perm()), "chmod 600 "+shq(filepath.Join(dir, d.Name())))
		}
		if strings.HasSuffix(d.Name(), ".keyring") && strings.Contains(readSmall(filepath.Join(dir, d.Name())), "[keyring]") {
			r.add(SevMedium, "Keyring is stored unencrypted", ".local/share/keyrings/"+d.Name(),
				"plaintext keyring format (no login password set)",
				"set a login keyring password so the store is encrypted at rest")
		}
	}
}

// --------------------------------------------------------------- services

func checkLoopbackServices(e *Env, r *Result) {
	eps := e.Opts.Probe
	if len(eps) == 0 {
		eps = DefaultEndpoints
	}
	client := &http.Client{Timeout: 3 * time.Second,
		// Never follow a redirect: a probed service must not send the audit off-host.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	reached := 0
	for _, ep := range eps {
		req, err := http.NewRequest(http.MethodGet, ep.URL, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Origin", "https://evil.example")
		resp, err := client.Do(req)
		if err != nil {
			r.evidence("%s unreachable (%s)", ep.Name, ep.URL)
			continue
		}
		reached++
		acao := resp.Header.Get("Access-Control-Allow-Origin")
		r.evidence("%s %s -> %d acao=%q", ep.Name, ep.URL, resp.StatusCode, acao)
		resp.Body.Close()
		if acao == "*" || acao == "https://evil.example" {
			r.add(SevMedium, "Loopback service reflects an arbitrary CORS origin", ep.Name,
				fmt.Sprintf("Access-Control-Allow-Origin: %s for Origin https://evil.example", acao),
				"allowlist only the local origins the UI uses")
		}
		authReq, err := http.NewRequest(http.MethodGet, ep.URL, nil)
		if err != nil {
			continue
		}
		authResp, err := client.Do(authReq)
		if err != nil {
			r.evidence("%s no-origin auth probe unreachable after CORS probe (%s)", ep.Name, ep.URL)
			r.add(SevLow, "Loopback service authentication probe failed", ep.Name,
				fmt.Sprintf("GET %s without Origin failed after the CORS probe succeeded: %v", ep.URL, err),
				"re-run the audit when the local service is stable; do not treat partial evidence as authenticated")
			continue
		}
		r.evidence("%s no-origin %s -> %d", ep.Name, ep.URL, authResp.StatusCode)
		authResp.Body.Close()
		if authResp.StatusCode == http.StatusOK {
			r.add(SevLow, "Loopback service answers unauthenticated requests", ep.Name,
				fmt.Sprintf("GET %s returned 200 without credentials", ep.URL),
				"require authentication, or prevent other host users from reaching the service")
		}
		if authResp.StatusCode >= http.StatusInternalServerError {
			r.add(SevLow, "Loopback service authentication probe is inconclusive", ep.Name,
				fmt.Sprintf("GET %s returned %d without credentials", ep.URL, authResp.StatusCode),
				"restore the service and re-run the audit; do not treat a server error as proof of authentication")
		}
	}
	if reached == 0 {
		r.skip("none of the probed loopback services are running")
	}
}

// composeDefaults are credential values that ship as examples and must never
// reach a running stack.
var composeDefaults = regexp.MustCompile(`(?i)(password|secret|salt|token)\s*[:=]\s*["']?(changeme|change_me|admin|password|postgres|secret|mysecret|langfuse|1234|test)["']?\s*$`)

func checkContainerStack(e *Env, r *Result) {
	roots := []string{e.homePath("10-layer-stack"), e.homePath("docker"), e.homePath("Projects")}
	for _, repo := range e.Opts.Repos {
		roots = append(roots, repo)
	}
	files := 0
	for _, root := range roots {
		walkFiles(root, 5, func(p string, d fs.DirEntry) {
			n := d.Name()
			if !strings.HasPrefix(n, "docker-compose") && !strings.HasPrefix(n, "compose") || (!strings.HasSuffix(n, ".yml") && !strings.HasSuffix(n, ".yaml")) {
				return
			}
			files++
			body := readSmall(p)
			loc := p
			latest, limits, privileged := 0, false, 0
			for i, l := range strings.Split(body, "\n") {
				t := strings.TrimSpace(l)
				switch {
				case composeDefaults.MatchString(t):
					r.add(SevHigh, "Compose file carries a default credential", fmt.Sprintf("%s:%d", loc, i+1),
						"a password/secret is set to a well-known example value",
						"require the value from the environment: ${VAR:?set in .env} and generate a random secret")
				case strings.HasPrefix(t, "image:") && (strings.HasSuffix(t, ":latest") || !strings.Contains(strings.TrimPrefix(t, "image:"), ":")):
					latest++
				case t == "privileged: true":
					privileged++
					r.add(SevHigh, "Container runs privileged", fmt.Sprintf("%s:%d", loc, i+1),
						"privileged: true disables container isolation", "drop privileged and grant only the capabilities needed")
				case strings.Contains(t, "/var/run/docker.sock") || strings.Contains(t, "/run/podman/podman.sock"):
					r.add(SevHigh, "Container mounts the container socket", fmt.Sprintf("%s:%d", loc, i+1),
						"socket access is equivalent to root on the host", "remove the mount or use a read-only socket proxy")
				case t == "network_mode: host":
					r.add(SevMedium, "Container uses host networking", fmt.Sprintf("%s:%d", loc, i+1),
						"host networking bypasses published-port scoping", "publish ports on 127.0.0.1 instead")
				case strings.HasPrefix(t, "mem_limit:") || strings.HasPrefix(t, "cpus:") || t == "deploy:":
					limits = true
				}
				if strings.HasPrefix(t, "- \"0.0.0.0:") || strings.HasPrefix(t, "- 0.0.0.0:") {
					r.add(SevHigh, "Port published on every interface", fmt.Sprintf("%s:%d", loc, i+1),
						t, "bind the published port to 127.0.0.1")
				}
			}
			if latest > 0 {
				r.add(SevMedium, "Container images are not pinned", loc,
					fmt.Sprintf("%d image reference(s) use :latest or no tag", latest),
					"pin each image to a digest or an exact version so updates are deliberate and reproducible")
			}
			if !limits {
				r.add(SevLow, "Compose services declare no resource limits", loc,
					"no mem_limit/cpus/deploy.resources in the file",
					"add mem_limit and cpus per service so the stack cannot starve the workstation")
			}
			r.evidence("%s: images_unpinned=%d privileged=%d limits=%v", loc, latest, privileged, limits)
		})
	}
	if files == 0 {
		r.skip("no compose files found in the audited scope")
	}
}

// ----------------------------------------------------------------- kernel

func checkCPUMitigations(e *Env, r *Result) {
	dir := "/sys/devices/system/cpu/vulnerabilities"
	ents, err := os.ReadDir(dir)
	if err != nil {
		r.skip("no " + dir + " (not a Linux host or sysfs unavailable)")
		return
	}
	for _, d := range ents {
		v := strings.TrimSpace(readSmall(filepath.Join(dir, d.Name())))
		r.evidence("%s: %s", d.Name(), v)
		switch {
		case strings.HasPrefix(v, "Vulnerable"):
			sev := SevMedium
			if strings.Contains(v, "SMT") || strings.Contains(v, "no microcode") {
				sev = SevHigh
			}
			r.add(sev, "CPU is vulnerable to "+d.Name(), d.Name(), v,
				"install the microcode package for the CPU (amd-ucode/intel-ucode), keep mitigations at their defaults, and reboot")
		case strings.Contains(v, "Mitigation") && strings.Contains(v, "SMT vulnerable"):
			r.add(SevMedium, "Mitigation incomplete while SMT is on: "+d.Name(), d.Name(), v,
				"accept the risk for a single-user desktop, or boot with nosmt to close it")
		}
	}
}

func checkFirmware(e *Env, r *Result) {
	if !have("fwupdmgr") {
		r.add(SevLow, "No firmware update tooling", "fwupd",
			"fwupdmgr is not installed, so firmware updates are never applied",
			"sudo pacman -S fwupd && fwupdmgr refresh && fwupdmgr get-updates")
		return
	}
	// get-updates exits 0 only when at least one update is available (2 = none).
	out, _, err := e.cmdOut("fwupdmgr", "get-updates", "--no-unreported-check", "--no-metadata-check")
	r.evidence("fwupdmgr get-updates: %s", firstLine(out))
	if err == nil && strings.TrimSpace(out) != "" {
		r.add(SevMedium, "Firmware updates are available", "fwupd", firstLine(out),
			"review `fwupdmgr get-updates`, then `fwupdmgr update`")
	}
	if out, _, err := e.cmdOut("fwupdmgr", "security", "--force"); err == nil && out != "" {
		r.evidence("fwupdmgr security: %s", firstLine(out))
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(l, "! ") && (strings.Contains(l, "Secure Boot") || strings.Contains(l, "IOMMU") || strings.Contains(l, "SPI")) {
				r.add(SevLow, "Firmware security attribute not met", strings.TrimSpace(l),
					"reported by fwupdmgr security", "enable the setting in UEFI setup if the platform supports it")
			}
		}
	}
}

// kernel command-line parameters that should be present on this workstation.
var wantedCmdline = []struct {
	key, why, fix string
	sev           Severity
}{
	{"lsm=", "the LSM stack (and therefore AppArmor) is left to the kernel default", "add lsm=landlock,lockdown,yama,integrity,apparmor,bpf", SevMedium},
	{"apparmor=1", "AppArmor is not enabled at boot", "add apparmor=1 security=apparmor", SevMedium},
	{"audit=1", "auditd starts without the kernel audit backlog enabled", "add audit=1 audit_backlog_limit=8192", SevLow},
	{"init_on_alloc=1", "freed heap pages are not zeroed on allocation", "add init_on_alloc=1 init_on_free=1", SevLow},
	{"slab_nomerge", "slab caches are merged, which eases heap exploitation", "add slab_nomerge", SevLow},
	{"lockdown=", "kernel lockdown is off", "add lockdown=integrity (requires Secure Boot to be meaningful)", SevLow},
}

func checkKernelCmdline(e *Env, r *Result) {
	cmdline := strings.TrimSpace(readSmall("/proc/cmdline"))
	if cmdline == "" {
		r.skip("/proc/cmdline unreadable")
		return
	}
	r.evidence("cmdline: %s", cmdline)
	for _, w := range wantedCmdline {
		if !strings.Contains(cmdline, w.key) {
			r.add(w.sev, "Kernel parameter missing: "+strings.TrimSuffix(w.key, "="), "/proc/cmdline", w.why, w.fix+" (see root_commands for the bootloader edit)")
		}
	}
	if strings.Contains(cmdline, "mitigations=off") {
		r.add(SevHigh, "CPU mitigations disabled on the kernel command line", "/proc/cmdline",
			"mitigations=off turns off every speculative-execution mitigation", "remove mitigations=off")
	}
	if strings.Contains(cmdline, "apparmor=0") || strings.Contains(cmdline, "selinux=0 security=none") {
		r.add(SevHigh, "Mandatory access control disabled at boot", "/proc/cmdline", cmdline, "remove apparmor=0")
	}
}

var wantedSysctl = []struct {
	key, want, why string
	sev            Severity
}{
	{"kernel/randomize_va_space", "2", "full ASLR", SevHigh},
	{"kernel/kptr_restrict", "1|2", "kernel pointers hidden from unprivileged readers", SevMedium},
	{"kernel/dmesg_restrict", "1", "kernel log restricted to root", SevMedium},
	{"kernel/unprivileged_bpf_disabled", "1|2", "unprivileged BPF disabled", SevMedium},
	{"kernel/yama/ptrace_scope", "1|2|3", "ptrace restricted to descendants", SevMedium},
	{"net/ipv4/tcp_syncookies", "1", "SYN flood protection", SevLow},
	{"net/ipv4/conf/all/rp_filter", "1|2", "reverse path filtering", SevLow},
	{"net/ipv4/ip_forward", "0", "no routing between interfaces", SevLow},
	{"net/ipv4/conf/all/accept_redirects", "0", "ICMP redirects ignored", SevLow},
	{"net/ipv4/conf/all/send_redirects", "0", "no ICMP redirects sent", SevLow},
	{"net/ipv6/conf/all/accept_ra", "0", "router advertisements ignored", SevLow},
	{"fs/protected_hardlinks", "1", "hardlink protection", SevLow},
	{"fs/protected_symlinks", "1", "symlink protection", SevLow},
	{"fs/suid_dumpable", "0", "no core dumps from setuid binaries", SevLow},
}

func checkSysctl(e *Env, r *Result) {
	read := 0
	for _, w := range wantedSysctl {
		got := strings.Fields(readSmall("/proc/sys/" + w.key))
		if len(got) == 0 {
			continue
		}
		read++
		name := strings.ReplaceAll(w.key, "/", ".")
		r.evidence("%s = %s", name, got[0])
		if !slices.Contains(strings.Split(w.want, "|"), got[0]) {
			r.add(w.sev, "sysctl is not hardened: "+name, name,
				fmt.Sprintf("%s = %s, want %s (%s)", name, got[0], strings.ReplaceAll(w.want, "|", " or "), w.why),
				fmt.Sprintf("echo '%s = %s' | sudo tee -a /etc/sysctl.d/99-hardening.conf && sudo sysctl --system", name, strings.Split(w.want, "|")[0]))
		}
	}
	if read == 0 {
		r.skip("/proc/sys unreadable")
	}
}

// securityTools: what each tool is for, and how its absence or inactivity
// shows up in the report.
var securityTools = []struct {
	bin, unit, purpose, install string
	sev                         Severity
}{
	{"aa-status", "apparmor.service", "AppArmor confines applications with per-binary mandatory access control profiles", "sudo pacman -S apparmor && sudo systemctl enable --now apparmor", SevMedium},
	{"auditctl", "auditd.service", "auditd records syscall-level audit events (execve, credential file access) for later review", "sudo pacman -S audit && sudo systemctl enable --now auditd", SevMedium},
	{"usbguard", "usbguard.service", "usbguard allowlists USB devices by descriptor, blocking rogue HID/mass-storage devices plugged into the host", "sudo pacman -S usbguard && sudo systemctl enable --now usbguard (generate a policy from the devices you own first)", SevLow},
	{"aide", "", "aide builds a signed file-integrity database so later scans show which system files changed", "sudo pacman -S aide && sudo aide --init", SevLow},
	{"arch-audit", "", "arch-audit lists installed packages with known CVEs from the Arch security tracker", "sudo pacman -S arch-audit", SevMedium},
	{"tetragon", "tetragon.service", "Tetragon is an eBPF runtime-security sensor: it observes and can block process, file and network events by policy", "install from AUR (tetragon-bin) if runtime enforcement beyond auditd is wanted", SevLow},
	{"bwrap", "", "bubblewrap is the unprivileged sandbox used by flatpak and container profiles", "sudo pacman -S bubblewrap", SevLow},
}

func checkSecurityTooling(e *Env, r *Result) {
	for _, t := range securityTools {
		if !have(t.bin) {
			r.add(t.sev, "Not installed: "+t.bin, t.bin, t.purpose, t.install)
			r.evidence("%s: not installed", t.bin)
			continue
		}
		state := "installed"
		if t.unit != "" {
			if out, ok, _ := e.cmdOut("systemctl", "is-active", t.unit); ok {
				state = strings.TrimSpace(out)
				if state != "active" {
					r.add(t.sev, "Installed but not running: "+t.bin, t.unit,
						fmt.Sprintf("%s is %s. %s", t.unit, state, t.purpose),
						"sudo systemctl enable --now "+t.unit)
				}
			}
		}
		r.evidence("%s: %s", t.bin, state)
	}
	if have("aa-status") {
		if out, ok, err := e.cmdOut("aa-status", "--json"); ok && err == nil {
			r.evidence("aa-status: %s", firstLine(out))
		} else {
			r.evidence("aa-status needs root to enumerate profiles (see root_commands)")
		}
	}
	if have("firejail") && have("bwrap") {
		r.add(SevLow, "Two sandbox stacks installed", "firejail",
			"firejail is setuid-root and has a history of local privilege escalation; bubblewrap covers the same ground unprivileged",
			"sudo pacman -Rns firejail and sandbox with bubblewrap/podman")
	}
}

func checkPackageUpdates(e *Env, r *Result) {
	ran := false
	if have("arch-audit") {
		ran = true
		out, _, _ := e.cmdOut("arch-audit", "-u")
		lines := nonEmptyLines(out)
		r.evidence("arch-audit -u: %d package(s) with known vulnerabilities", len(lines))
		for _, l := range lines {
			sev := SevMedium
			ll := strings.ToLower(l)
			if strings.Contains(ll, "critical") {
				sev = SevCritical
			} else if strings.Contains(ll, "high") {
				sev = SevHigh
			}
			r.add(sev, "Installed package has a known vulnerability", strings.TrimSpace(l),
				"reported by arch-audit", "sudo pacman -Syu")
		}
	}
	if have("checkupdates") {
		ran = true
		out, _, _ := e.cmdOut("checkupdates")
		n := len(nonEmptyLines(out))
		r.evidence("checkupdates: %d pending update(s)", n)
		if n > 50 {
			r.add(SevMedium, "System is far behind on updates", "pacman",
				fmt.Sprintf("%d packages have updates pending", n), "sudo pacman -Syu")
		}
	}
	if !ran {
		r.skip("neither arch-audit nor checkupdates is installed")
	}
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}
