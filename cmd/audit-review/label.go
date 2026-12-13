package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Label is one judgement on one finding.
type Label struct {
	FindingRef
	Label  string `json:"label"`
	Reason string `json:"reason,omitempty"`
	Source string `json:"source"` // model, retry, or missing
}

// Labels is a complete label set for one kit.
type Labels struct {
	Tool      string  `json:"tool"`
	Version   string  `json:"version"`
	RunID     string  `json:"run_id"`
	ReportSHA string  `json:"report_sha256"`
	PromptSHA string  `json:"prompt_sha256"`
	Model     string  `json:"model"`
	Seed      int     `json:"seed"`
	Endpoint  string  `json:"endpoint"`
	Labels    []Label `json:"labels"`
}

var labelNames = []string{"CONFIRMED", "UNVERIFIED", "CLEAN"}

func cmdLabel(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("label", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kit := fs.String("kit", "", "kit directory from audit-review kit")
	model := fs.String("model", getenv("SECURITY_AUDIT_MODEL"), "model name served by the endpoint (default SECURITY_AUDIT_MODEL)")
	endpoint := fs.String("endpoint", envDefault(getenv, "SECURITY_AUDIT_LLM_URL", "http://127.0.0.1:12434/v1"), "OpenAI-compatible base URL (default SECURITY_AUDIT_LLM_URL)")
	seedDefault, _ := strconv.Atoi(envDefault(getenv, "SECURITY_AUDIT_MODEL_SEED", "0"))
	seed := fs.Int("seed", seedDefault, "sampling seed sent with temperature 0 (default SECURITY_AUDIT_MODEL_SEED or 0)")
	keyFile := fs.String("key-file", getenv("SECURITY_AUDIT_LLM_KEY_FILE"), "file holding the endpoint's bearer key (default SECURITY_AUDIT_LLM_KEY_FILE)")
	allowRemote := fs.Bool("allow-remote", false, "allow a non-loopback endpoint; audit evidence names credential locations")
	timeout := fs.Duration("timeout", 10*time.Minute, "per-request timeout")
	maxTokens := fs.Int("max-tokens", 1024, "max completion tokens per chunk")
	out := fs.String("out", "", "label set to write (default <kit>/labels-<model>-s<seed>.json)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *kit == "" || *model == "" {
		fmt.Fprintln(stderr, "audit-review label: --kit and --model are required")
		return 2
	}
	if err := checkEndpoint(*endpoint, *allowRemote); err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 2
	}
	key, err := readKey(*keyFile)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 2
	}
	m, err := loadManifest(*kit)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 2
	}
	run := fmt.Sprintf("%s-s%d", modelSlug(*model), *seed)
	if *out == "" {
		*out = filepath.Join(*kit, "labels-"+run+".json")
	}
	// The cache is keyed by every setting that changes a reply, so a reply
	// is never credited to a different model, seed, endpoint or prompt.
	settings := fmt.Sprintf("%s\x00%d\x00%s\x00%d\x00%s", *model, *seed, strings.TrimRight(*endpoint, "/"), *maxTokens, m.PromptSHA)
	rawDir := filepath.Join(*kit, "raw-"+run+"-"+short(sha([]byte(settings)))[:8])
	if err := os.MkdirAll(rawDir, 0o700); err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 1
	}
	c := newClient(*endpoint, key, *model, *seed, *maxTokens, *timeout)

	l, err := labelKit(*kit, rawDir, m, c, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 1
	}
	l.Endpoint = *endpoint
	b, _ := json.MarshalIndent(l, "", "  ")
	if err := writeReplace(*out, append(b, '\n')); err != nil {
		fmt.Fprintln(stderr, "audit-review label:", err)
		return 1
	}
	missing := 0
	for _, x := range l.Labels {
		if x.Source == "missing" {
			missing++
		}
	}
	fmt.Fprintf(stdout, "audit-review: wrote %s: %d labels, %d missing\n", *out, len(l.Labels)-missing, missing)
	if missing > 0 {
		return 1
	}
	return 0
}

// completer is the model call, swapped out in tests.
type completer interface {
	complete(system, user string) (string, error)
}

// labelKit labels every chunk. A raw reply already on disk is reused, so an
// interrupted run resumes without re-asking the model.
func labelKit(kit, rawDir string, m *Manifest, c completer, stderr io.Writer) (*Labels, error) {
	byID := map[string]FindingRef{}
	for _, f := range m.Findings {
		byID[f.ID] = f
	}
	titles := map[string]string{}
	for _, r := range m.Results {
		titles[r.Check] = r.Title
	}
	// Requests use the kit's own prompt, verified against the manifest, so a
	// reply is always produced by the prompt the label set records.
	pb, err := os.ReadFile(filepath.Join(kit, "prompt.md"))
	if err != nil {
		return nil, err
	}
	if sha(pb) != m.PromptSHA {
		return nil, fmt.Errorf("prompt.md does not match the manifest prompt hash; rebuild the kit")
	}
	prompt := string(pb)
	l := &Labels{Tool: "audit-review", Version: version, RunID: m.RunID, ReportSHA: m.ReportSHA, PromptSHA: m.PromptSHA}
	if cc, ok := c.(*client); ok {
		l.Model, l.Seed = cc.model, cc.seed
	}
	for _, ch := range m.Chunks {
		body, err := os.ReadFile(filepath.Join(kit, ch.File))
		if err != nil {
			return nil, err
		}
		if sha(body) != ch.SHA {
			return nil, fmt.Errorf("%s does not match its manifest hash; rebuild the kit", ch.File)
		}
		reply, err := cachedComplete(c, prompt, filepath.Join(rawDir, ch.File), string(body))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ch.File, err)
		}
		got := parseLabels(reply, ch.IDs)
		var miss []FindingRef
		for _, id := range ch.IDs {
			if _, ok := got[id]; !ok {
				miss = append(miss, byID[id])
			}
		}
		// A small model that skips findings in a chunk usually answers when
		// asked about one finding at a time.
		retry := map[string][2]string{}
		for _, f := range miss {
			one := renderChunk(ch.Check, titles[ch.Check], ch.Target, []FindingRef{f})
			reply, err := cachedComplete(c, prompt, filepath.Join(rawDir, strings.TrimSuffix(ch.File, ".txt")+"."+f.ID+".txt"), string(one))
			if err != nil {
				fmt.Fprintf(stderr, "audit-review label: %s retry: %v\n", f.ID, err)
				continue
			}
			for k, v := range parseLabels(reply, []string{f.ID}) {
				retry[k] = v
			}
		}
		for _, id := range ch.IDs {
			x := Label{FindingRef: byID[id], Source: "model"}
			if v, ok := got[id]; ok {
				x.Label, x.Reason = v[0], v[1]
			} else if v, ok := retry[id]; ok {
				x.Label, x.Reason, x.Source = v[0], v[1], "retry"
			} else {
				x.Label, x.Source = "UNVERIFIED", "missing"
				x.Reason = "model returned no valid label"
			}
			l.Labels = append(l.Labels, x)
		}
	}
	return l, nil
}

func cachedComplete(c completer, system, path, user string) (string, error) {
	if b, err := os.ReadFile(path); err == nil {
		return string(b), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	reply, err := c.complete(system, user)
	if err != nil {
		return "", err
	}
	return reply, writeNew(path, []byte(reply))
}

var (
	thinkBlock = regexp.MustCompile(`(?s)<think>.*?</think>`)
	labelLine  = regexp.MustCompile(`(?im)^[\s>*\x60•-]*\**\s*(F\d{4,})\s*\**\s*[|:,–—-]+\s*\**\s*(CONFIRMED|UNVERIFIED|CLEAN)\b\**\s*(?:[|:,–—-]+\s*(.*?))?[\s\x60*]*$`)
)

// parseLabels keeps the first valid label for each expected id and ignores
// anything else the model wrote.
func parseLabels(reply string, ids []string) map[string][2]string {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	got := map[string][2]string{}
	for _, mm := range labelLine.FindAllStringSubmatch(thinkBlock.ReplaceAllString(reply, ""), -1) {
		id := strings.ToUpper(mm[1])
		if !want[id] {
			continue
		}
		if _, dup := got[id]; dup {
			continue
		}
		reason := strings.Trim(strings.TrimSpace(mm[3]), "*`")
		if len(reason) > 300 {
			reason = reason[:300]
		}
		got[id] = [2]string{strings.ToUpper(mm[2]), reason}
	}
	return got
}

type client struct {
	base, key, model string
	seed, maxTokens  int
	http             *http.Client
}

func newClient(endpoint, key, model string, seed, maxTokens int, timeout time.Duration) *client {
	return &client{base: strings.TrimRight(endpoint, "/"), key: key, model: model, seed: seed, maxTokens: maxTokens,
		http: &http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("endpoint redirected; refusing to follow (evidence must reach only the configured endpoint)")
		}}}
}

func (c *client) complete(system, user string) (string, error) {
	req := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature": 0,
		"top_p":       1,
		"seed":        c.seed,
		"max_tokens":  c.maxTokens,
		"stream":      false,
	}
	body, _ := json.Marshal(req)
	r, err := http.NewRequest(http.MethodPost, c.base+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	r.Header.Set("Content-Type", "application/json")
	if c.key != "" {
		r.Header.Set("Authorization", "Bearer "+c.key)
	}
	resp, err := c.http.Do(r)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	rb, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("endpoint returned %s: %s", resp.Status, strings.TrimSpace(string(rb[:min(len(rb), 300)])))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(rb, &out); err != nil {
		return "", fmt.Errorf("endpoint reply: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", errors.New("endpoint reply has no choices")
	}
	return out.Choices[0].Message.Content, nil
}

// checkEndpoint keeps evidence on the machine unless the operator opts out.
func checkEndpoint(raw string, allowRemote bool) error {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("endpoint %q is not an http(s) URL", raw)
	}
	if u.User != nil {
		return errors.New("endpoint embeds credentials; use SECURITY_AUDIT_LLM_KEY_FILE")
	}
	host := u.Hostname()
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	if !allowRemote {
		return fmt.Errorf("endpoint %s is not loopback; audit evidence names credential locations (use --allow-remote to override)", host)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("remote endpoint %s must use https", host)
	}
	return nil
}

// readKey returns the first non-comment line of an owner-only key file.
func readKey(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	info, err := os.Lstat(path)
	if err != nil {
		return "", fmt.Errorf("key file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("key file is not a regular file: %s", path)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("key file permissions are not owner-only: %s", path)
	}
	parent := filepath.Dir(path)
	parentInfo, err := os.Stat(parent)
	if err != nil {
		return "", fmt.Errorf("key file directory: %w", err)
	}
	if !parentInfo.IsDir() || parentInfo.Mode().Perm()&0o022 != 0 {
		return "", fmt.Errorf("key file directory is replaceable by another local user: %s", parent)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("key file: %w", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			return line, nil
		}
	}
	return "", errors.New("key file is empty")
}

func modelSlug(m string) string {
	return strings.Trim(regexp.MustCompile(`[^A-Za-z0-9._-]+`).ReplaceAllString(m, "_"), "_.")
}

func envDefault(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}
