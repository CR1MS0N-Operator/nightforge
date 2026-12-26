package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/audit"
)

//go:embed prompt.md
var systemPrompt string

const fieldLimit = 220

// Manifest is the kit's index: which finding is in which chunk, and the
// hashes that make a label set traceable to the exact inputs.
type Manifest struct {
	Tool         string              `json:"tool"`
	Version      string              `json:"version"`
	RunID        string              `json:"run_id"`
	Report       string              `json:"report"`
	ReportSHA    string              `json:"report_sha256"`
	Diff         string              `json:"diff,omitempty"`
	PromptSHA    string              `json:"prompt_sha256"`
	ChunkSize    int                 `json:"chunk_size"`
	Chunks       []Chunk             `json:"chunks"`
	Findings     []FindingRef        `json:"findings"`
	Results      []ResultRef         `json:"results"`
	RootCommands []audit.RootCommand `json:"root_commands"`
	Provenance   *audit.Provenance   `json:"provenance,omitempty"`
}

type Chunk struct {
	File   string   `json:"file"`
	SHA    string   `json:"sha256"`
	Check  string   `json:"check"`
	Target string   `json:"target,omitempty"`
	IDs    []string `json:"ids"`
}

// FindingRef identifies a finding across runs by the same key auditctl's
// diff uses: check, target, title, location.
type FindingRef struct {
	ID       string         `json:"id"`
	Check    string         `json:"check"`
	Target   string         `json:"target,omitempty"`
	Category string         `json:"category"`
	Severity audit.Severity `json:"severity"`
	Title    string         `json:"title"`
	Location string         `json:"location,omitempty"`
	Detail   string         `json:"detail,omitempty"`
	Fix      string         `json:"fix,omitempty"` // remediation; shown in the report, never sent to the model
	Hint     string         `json:"hint,omitempty"`
	Change   string         `json:"change,omitempty"` // "new" when the diff lists it
}

func (f FindingRef) Key() string {
	return f.Check + "\x00" + f.Target + "\x00" + f.Title + "\x00" + f.Location
}

type ResultRef struct {
	Check    string       `json:"check"`
	Title    string       `json:"title"`
	Category string       `json:"category"`
	Target   string       `json:"target,omitempty"`
	Status   audit.Status `json:"status"`
	Summary  string       `json:"summary,omitempty"`
	Findings int          `json:"findings"`
}

func cmdKit(args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	report := fs.String("report", "", "auditctl JSON report (default $SECURITY_AUDIT_OUT/latest.json)")
	diffPath := fs.String("diff", "", "auditctl diff JSON (default diff-<run-id>.json next to the report, if present)")
	out := fs.String("out", "", "kit directory to create (default review-<run-id> next to the report)")
	chunk := fs.Int("chunk", 12, "maximum findings per chunk")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *chunk < 1 {
		fmt.Fprintln(stderr, "audit-review: --chunk must be at least 1")
		return 2
	}
	if *report == "" {
		dir, err := defaultOut(getenv)
		if err != nil {
			fmt.Fprintln(stderr, "audit-review:", err)
			return 2
		}
		*report = filepath.Join(dir, "latest.json")
	}
	m, files, err := buildKit(*report, *diffPath, *chunk)
	if err != nil {
		fmt.Fprintln(stderr, "audit-review:", err)
		return 2
	}
	if *out == "" {
		*out = filepath.Join(filepath.Dir(*report), "review-"+m.RunID)
	}
	if err := writeKit(*out, m, files); err != nil {
		fmt.Fprintln(stderr, "audit-review:", err)
		return 1
	}
	fmt.Fprintf(stdout, "audit-review: kit %s: run %s, %d findings in %d chunks, prompt sha256 %s\n",
		*out, m.RunID, len(m.Findings), len(m.Chunks), m.PromptSHA)
	return 0
}

func defaultOut(getenv func(string) string) (string, error) {
	if v := getenv("SECURITY_AUDIT_OUT"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "security-audit", "runs"), nil
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func runID(rep *audit.Report) string {
	if rep.Provenance != nil && rep.Provenance.RunID != "" {
		return rep.Provenance.RunID
	}
	return rep.StartedAt.UTC().Format("20060102T150405Z")
}

// buildKit is pure: same report and diff bytes give the same manifest and
// chunk files, byte for byte.
func buildKit(reportPath, diffPath string, chunkSize int) (*Manifest, map[string][]byte, error) {
	raw, err := os.ReadFile(reportPath)
	if err != nil {
		return nil, nil, err
	}
	var rep audit.Report
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", reportPath, err)
	}
	if rep.Tool == "" || rep.StartedAt.IsZero() {
		return nil, nil, fmt.Errorf("%s is not an auditctl report", reportPath)
	}
	id := runID(&rep)
	m := &Manifest{
		Tool: "audit-review", Version: version, RunID: id,
		Report: filepath.Base(reportPath), ReportSHA: sha(raw),
		PromptSHA: sha([]byte(systemPrompt)), ChunkSize: chunkSize,
		RootCommands: rep.RootCommands, Provenance: rep.Provenance,
		Chunks: []Chunk{}, Findings: []FindingRef{}, Results: []ResultRef{},
	}

	newKeys := map[string]bool{}
	if diffPath == "" {
		cand := filepath.Join(filepath.Dir(reportPath), "diff-"+id+".json")
		if _, err := os.Stat(cand); err == nil {
			diffPath = cand
		}
	}
	files := map[string][]byte{}
	if diffPath != "" {
		db, err := os.ReadFile(diffPath)
		if err != nil {
			return nil, nil, err
		}
		var d audit.Diff
		if err := json.Unmarshal(db, &d); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", diffPath, err)
		}
		for _, c := range d.New {
			newKeys[c.Check+"\x00"+c.Target+"\x00"+c.Finding.Title+"\x00"+c.Finding.Location] = true
		}
		m.Diff = filepath.Base(diffPath)
		files["diff.json"] = db
	}

	n := 0
	for _, r := range rep.Results {
		m.Results = append(m.Results, ResultRef{r.ID, r.Title, r.Category, r.Target, r.Status, r.Summary, len(r.Findings)})
		var refs []FindingRef
		for _, f := range r.Findings {
			n++
			ref := FindingRef{
				ID: fmt.Sprintf("F%04d", n), Check: r.ID, Target: r.Target, Category: r.Category,
				Severity: f.Severity, Title: f.Title, Location: f.Location,
				Detail: clip(f.Detail), Fix: clip(f.Remediation), Hint: pathHint(f.Location, f.Detail, r.Target != ""),
			}
			if newKeys[ref.Key()] {
				ref.Change = "new"
			}
			refs = append(refs, ref)
		}
		m.Findings = append(m.Findings, refs...)
		for i := 0; i < len(refs); i += chunkSize {
			part := refs[i:min(i+chunkSize, len(refs))]
			name := fmt.Sprintf("chunk-%03d.txt", len(m.Chunks)+1)
			body := renderChunk(r.ID, r.Title, r.Target, part)
			c := Chunk{File: name, SHA: sha(body), Check: r.ID, Target: r.Target}
			for _, f := range part {
				c.IDs = append(c.IDs, f.ID)
			}
			m.Chunks = append(m.Chunks, c)
			files[name] = body
		}
	}
	files["prompt.md"] = []byte(systemPrompt)
	return m, files, nil
}

// renderChunk is the exact user message the model receives.
func renderChunk(check, title, target string, fs []FindingRef) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "Check: %s (%s)\n", check, oneLine(title))
	if target != "" {
		fmt.Fprintf(&b, "Repository: %s\n", filepath.Base(target))
	}
	fmt.Fprintf(&b, "Label each of these %d findings.\n\n", len(fs))
	for _, f := range fs {
		fmt.Fprintf(&b, "%s [%s] %s\n", f.ID, f.Severity, oneLine(f.Title))
		if f.Location != "" {
			fmt.Fprintf(&b, "  where: %s\n", oneLine(f.Location))
		}
		if f.Detail != "" {
			fmt.Fprintf(&b, "  detail: %s\n", oneLine(f.Detail))
		}
		if f.Hint != "" {
			fmt.Fprintf(&b, "  hint: %s\n", f.Hint)
		}
	}
	return []byte(b.String())
}

var (
	testPath  = regexp.MustCompile(`(?i)(^|[/._-])(tests?|testdata|testing|fixtures?|mocks?|spec|__tests__|examples?|samples?)([/._-]|$)|_test\.[a-z]+$`)
	docPath   = regexp.MustCompile(`(?i)(^|/)(docs?|documentation)/|(^|/)(README|CHANGELOG|CONTRIBUTING)[^/]*$`)
	ruleNames = regexp.MustCompile(`^rules? ([a-z0-9,_-]+)`)
)

// pathHint gives a small model the path context it would otherwise have to
// infer. The scanner reports only rule names and line numbers, never the
// value, so a path cannot show a match is a dummy: every credential match in
// a test, fixture or documentation path is hinted UNVERIFIED for the operator
// to check. Documentation hints apply only inside repositories: a Markdown
// file in the home directory is usually a transcript or note with real values.
func pathHint(loc, detail string, inRepo bool) string {
	if !ruleNames.MatchString(detail) {
		return ""
	}
	switch {
	case testPath.MatchString(loc):
		return "test or fixture path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"
	case inRepo && docPath.MatchString(loc):
		return "documentation path; the evidence cannot show whether the value is a dummy (label UNVERIFIED)"
	}
	return ""
}

func clip(s string) string {
	s = oneLine(s)
	if len(s) <= fieldLimit {
		return s
	}
	return s[:fieldLimit] + "…"
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func writeKit(dir string, m *Manifest, files map[string][]byte) error {
	if _, err := os.Lstat(dir); err == nil {
		return fmt.Errorf("%s already exists; kits are not overwritten", dir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for name, b := range files {
		if err := writeNew(filepath.Join(dir, name), b); err != nil {
			return err
		}
	}
	mb, _ := json.MarshalIndent(m, "", "  ")
	return writeNew(filepath.Join(dir, "manifest.json"), append(mb, '\n'))
}

// writeNew creates an owner-only file and refuses to follow or replace an
// existing path.
func writeNew(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// writeReplace atomically replaces a derived output (a label set or report)
// so a rerun can update it, but never writes through a symlink.
func writeReplace(path string, b []byte) error {
	if st, err := os.Lstat(path); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%s is a symlink; refusing to write through it", path)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

var (
	manifestChunkFile = regexp.MustCompile(`^chunk-[0-9]{3,}\.txt$`)
	manifestFindingID = regexp.MustCompile(`^F[0-9]{4,}$`)
)

func validateManifest(m *Manifest) error {
	seenChunks := map[string]bool{}
	seenFindings := map[string]bool{}
	for _, f := range m.Findings {
		if !manifestFindingID.MatchString(f.ID) {
			return fmt.Errorf("manifest.json: invalid finding id %q", f.ID)
		}
		if seenFindings[f.ID] {
			return fmt.Errorf("manifest.json: duplicate finding id %q", f.ID)
		}
		seenFindings[f.ID] = true
	}
	seenChunkIDs := map[string]bool{}
	for _, ch := range m.Chunks {
		if !manifestChunkFile.MatchString(ch.File) {
			return fmt.Errorf("manifest.json: invalid chunk file %q", ch.File)
		}
		if seenChunks[ch.File] {
			return fmt.Errorf("manifest.json: duplicate chunk file %q", ch.File)
		}
		seenChunks[ch.File] = true
		for _, id := range ch.IDs {
			if !manifestFindingID.MatchString(id) {
				return fmt.Errorf("manifest.json: invalid chunk finding id %q", id)
			}
			if !seenFindings[id] {
				return fmt.Errorf("manifest.json: unknown chunk finding id %q", id)
			}
			if seenChunkIDs[id] {
				return fmt.Errorf("manifest.json: finding id %q appears in multiple chunks", id)
			}
			seenChunkIDs[id] = true
		}
	}
	for id := range seenFindings {
		if !seenChunkIDs[id] {
			return fmt.Errorf("manifest.json: finding id %q is not assigned to a chunk", id)
		}
	}
	return nil
}

func loadManifest(dir string) (*Manifest, error) {
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifest.json: %w", err)
	}
	if err := validateManifest(&m); err != nil {
		return nil, err
	}
	return &m, nil
}
