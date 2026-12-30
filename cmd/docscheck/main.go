// Command docscheck validates repo-relative Markdown links and SVG
// well-formedness so dead documentation links fail CI (ROADMAP item 5).
package main

import (
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Result holds the files checked and the problems found.
type Result struct {
	MarkdownFiles int
	Links         int
	SVGFiles      int
	Problems      []Problem
}

// Problem is one dead link or malformed file, with source location.
type Problem struct {
	File    string
	Line    int
	Target  string
	Message string
}

func (p Problem) String() string {
	if p.Target != "" {
		return fmt.Sprintf("%s:%d: %s (%s)", p.File, p.Line, p.Message, p.Target)
	}
	return fmt.Sprintf("%s: %s", p.File, p.Message)
}

var linkPattern = regexp.MustCompile(`\]\(([^)\n]+)\)`)

var headingClosePattern = regexp.MustCompile(`\s+#+\s*$`)

// check walks root and returns all link and SVG problems. The .git directory
// is skipped.
func check(root string) (Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return Result{}, err
	}
	var res Result
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".svg" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if ext == ".svg" {
			res.SVGFiles++
			if msg := checkSVG(path); msg != "" {
				res.Problems = append(res.Problems, Problem{File: rel, Message: msg})
			}
			return nil
		}
		res.MarkdownFiles++
		links, problems, err := checkMarkdown(root, path, rel)
		if err != nil {
			return err
		}
		res.Links += links
		res.Problems = append(res.Problems, problems...)
		return nil
	})
	if err != nil {
		return res, err
	}
	sort.Slice(res.Problems, func(i, j int) bool {
		if res.Problems[i].File != res.Problems[j].File {
			return res.Problems[i].File < res.Problems[j].File
		}
		if res.Problems[i].Line != res.Problems[j].Line {
			return res.Problems[i].Line < res.Problems[j].Line
		}
		return res.Problems[i].Target < res.Problems[j].Target
	})
	return res, nil
}

func checkSVG(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Sprintf("cannot open SVG: %v", err)
	}
	defer f.Close()
	dec := xml.NewDecoder(f)
	rootSeen := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Sprintf("malformed SVG: %v", err)
		}
		if start, ok := tok.(xml.StartElement); ok && !rootSeen {
			rootSeen = true
			if start.Name.Local != "svg" {
				return fmt.Sprintf("root element is <%s>, want <svg>", start.Name.Local)
			}
		}
	}
	if !rootSeen {
		return "malformed SVG: no root element"
	}
	return ""
}

func checkMarkdown(root, path, rel string) (links int, problems []Problem, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}
	lines := strings.Split(string(data), "\n")
	anchorsCache := map[string]map[string]bool{}
	fence := ""
	inFence := false
	for i, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if inFence {
			if strings.HasPrefix(trimmed, fence) {
				inFence = false
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = true
			fence = trimmed[:3]
			continue
		}
		line := stripInlineCode(raw)
		for _, match := range linkPattern.FindAllStringSubmatch(line, -1) {
			target := cleanTarget(match[1])
			if target == "" || skipTarget(target) {
				continue
			}
			links++
			problem := checkTarget(root, path, rel, i+1, target, anchorsCache)
			if problem != nil {
				problems = append(problems, *problem)
			}
		}
	}
	return links, problems, nil
}

func stripInlineCode(line string) string {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		run := line[i:j]
		end := strings.Index(line[j:], run)
		if end < 0 {
			b.WriteString(run)
			i = j
			continue
		}
		i = j + end + len(run)
	}
	return b.String()
}

func cleanTarget(raw string) string {
	t := strings.TrimSpace(raw)
	if strings.HasPrefix(t, "<") {
		if end := strings.Index(t, ">"); end >= 0 {
			return t[1:end]
		}
		return ""
	}
	if fields := strings.Fields(t); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

func skipTarget(target string) bool {
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") ||
		strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "//") {
		return true
	}
	return false
}

func checkTarget(root, sourcePath, sourceRel string, line int, target string, anchorsCache map[string]map[string]bool) *Problem {
	pathPart, fragment, hasFragment := strings.Cut(target, "#")
	pathPart = strings.TrimSuffix(pathPart, "?")
	if pathPart == "" {
		if !hasFragment {
			return nil
		}
		anchors, err := markdownAnchors(sourcePath, anchorsCache)
		if err != nil {
			return &Problem{File: sourceRel, Line: line, Target: target, Message: err.Error()}
		}
		if !anchors[unescape(fragment)] {
			return &Problem{File: sourceRel, Line: line, Target: target, Message: "missing heading anchor"}
		}
		return nil
	}
	decoded := unescape(pathPart)
	var resolved string
	if strings.HasPrefix(decoded, "/") {
		resolved = filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(decoded, "/")))
	} else {
		resolved = filepath.Join(filepath.Dir(sourcePath), filepath.FromSlash(decoded))
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return &Problem{File: sourceRel, Line: line, Target: target, Message: "missing target"}
	}
	if hasFragment && strings.EqualFold(filepath.Ext(resolved), ".md") && !info.IsDir() {
		anchors, err := markdownAnchors(resolved, anchorsCache)
		if err != nil {
			return &Problem{File: sourceRel, Line: line, Target: target, Message: err.Error()}
		}
		if !anchors[unescape(fragment)] {
			return &Problem{File: sourceRel, Line: line, Target: target, Message: "missing heading anchor"}
		}
	}
	return nil
}

func unescape(s string) string {
	if decoded, err := url.PathUnescape(s); err == nil {
		return decoded
	}
	return s
}

func markdownAnchors(path string, cache map[string]map[string]bool) (map[string]bool, error) {
	if anchors, ok := cache[path]; ok {
		return anchors, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	anchors := map[string]bool{}
	seen := map[string]int{}
	inFence := false
	fence := ""
	for _, raw := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(raw)
		if inFence {
			if strings.HasPrefix(trimmed, fence) {
				inFence = false
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = true
			fence = trimmed[:3]
			continue
		}
		if !strings.HasPrefix(trimmed, "#") {
			continue
		}
		level := 0
		for level < len(trimmed) && trimmed[level] == '#' {
			level++
		}
		if level > 6 || (level < len(trimmed) && trimmed[level] != ' ') {
			continue
		}
		text := strings.TrimSpace(trimmed[level:])
		text = headingClosePattern.ReplaceAllString(text, "")
		base := githubSlug(text)
		if base == "" {
			continue
		}
		slug := base
		if n := seen[base]; n > 0 {
			slug = fmt.Sprintf("%s-%d", base, n)
		}
		seen[base]++
		anchors[slug] = true
	}
	cache[path] = anchors
	return anchors, nil
}

func githubSlug(text string) string {
	text = strings.ToLower(text)
	var b strings.Builder
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: docscheck [root]\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	root := "."
	if flag.NArg() > 0 {
		root = flag.Arg(0)
	}
	res, err := check(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "docscheck: %v\n", err)
		os.Exit(2)
	}
	if len(res.Problems) > 0 {
		for _, p := range res.Problems {
			fmt.Fprintln(os.Stderr, p.String())
		}
		fmt.Fprintf(os.Stderr, "docscheck: %d problem(s) across %d Markdown files and %d SVGs\n", len(res.Problems), res.MarkdownFiles, res.SVGFiles)
		os.Exit(1)
	}
	fmt.Printf("docscheck: %d repo-relative links in %d Markdown files and %d SVGs OK\n", res.Links, res.MarkdownFiles, res.SVGFiles)
}
