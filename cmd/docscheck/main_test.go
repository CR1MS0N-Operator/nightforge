package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// ROADMAP item 5 asks for broken repo-relative doc links to fail validation.
func TestCheckReportsBrokenLinksAndAnchors(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "docs", "guide.md"), "# Guide\n\n## Setup steps\n")
	writeFile(t, filepath.Join(root, "docs", "index.md"), strings.Join([]string{
		"# Index",
		"[ok](guide.md#setup-steps)",
		"[missing](missing.md)",
		"[bad anchor](guide.md#absent-heading)",
		"[self](#index)",
		"[external](https://example.com/page)",
		"[parent](../README.md#read-me)",
	}, "\n"))
	writeFile(t, filepath.Join(root, "README.md"), "# Read me\n")

	res, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 2 {
		t.Fatalf("problems = %v, want 2", res.Problems)
	}
	byTarget := map[string]string{}
	for _, p := range res.Problems {
		byTarget[p.Target] = p.Message
	}
	if got := byTarget["guide.md#absent-heading"]; got != "missing heading anchor" {
		t.Errorf("guide.md#absent-heading message = %q, want missing heading anchor", got)
	}
	if got := byTarget["missing.md"]; got != "missing target" {
		t.Errorf("missing.md message = %q, want missing target", got)
	}
}

// Links shown as code examples must not be validated as real links.
func TestCheckIgnoresLinksInsideCode(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "# Read me\n\n`[example](gone.md)`\n\n```markdown\n[example](gone.md)\n```\n")
	res, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 0 {
		t.Fatalf("problems = %v, want none", res.Problems)
	}
	if res.Links != 0 {
		t.Errorf("links = %d, want 0", res.Links)
	}
}

// ROADMAP item 5 asks for malformed SVG to fail validation.
func TestCheckReportsMalformedSVG(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "assets", "good.svg"), `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`)
	writeFile(t, filepath.Join(root, "assets", "broken.svg"), `<svg xmlns="http://www.w3.org/2000/svg"><rect></svg>`)
	res, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if res.SVGFiles != 2 {
		t.Errorf("SVG files = %d, want 2", res.SVGFiles)
	}
	if len(res.Problems) != 1 {
		t.Fatalf("problems = %v, want 1", res.Problems)
	}
	if res.Problems[0].File != "assets/broken.svg" || !strings.Contains(res.Problems[0].Message, "malformed SVG") {
		t.Errorf("problem = %+v, want malformed SVG for assets/broken.svg", res.Problems[0])
	}
}

// The repository itself must keep passing the documentation validation gate.
func TestRepositoryDocsAndSVGsAreValid(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test source")
	}
	root := filepath.Join(filepath.Dir(file), "..", "..")
	res, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) != 0 {
		var lines []string
		for _, p := range res.Problems {
			lines = append(lines, p.String())
		}
		t.Fatalf("repository docs have %d problem(s):\n%s", len(res.Problems), strings.Join(lines, "\n"))
	}
	if res.MarkdownFiles == 0 || res.SVGFiles == 0 {
		t.Fatalf("checked %d Markdown files and %d SVGs, want both > 0", res.MarkdownFiles, res.SVGFiles)
	}
}
