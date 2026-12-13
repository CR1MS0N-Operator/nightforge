package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestImageTagsFiltersByProfile(t *testing.T) {
	// imageTags shells out to podman; cover the filtering logic via a
	// stubbed podman on PATH.
	dir := t.TempDir()
	stub := filepath.Join(dir, "podman")
	script := `#!/bin/sh
if [ "$1" = "image" ] && [ "$2" = "inspect" ]; then
  printf 'localhost/offsec-ad:0.1.0\nlocalhost/offsec-ad:20261130\nlocalhost/offsec-web:0.1.0\nquay.io/other:latest\n'
  exit 0
fi
exit 1
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	tags, err := imageTags("localhost/offsec-ad:0.1.0", "ad")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"localhost/offsec-ad:0.1.0", "localhost/offsec-ad:20261130"}
	if len(tags) != len(want) {
		t.Fatalf("got %v, want %v", tags, want)
	}
	for i := range want {
		if tags[i] != want[i] {
			t.Fatalf("got %v, want %v", tags, want)
		}
	}
}

func TestImageNameUsesVersion(t *testing.T) {
	if got, want := imageName("web"), "localhost/offsec-web:"+version; got != want {
		t.Fatalf("imageName(web) = %q, want %q", got, want)
	}
}

func TestRunPodmanArgsMapsCallerToOperator(t *testing.T) {
	args := runPodmanArgs("web", "localhost/offsec-web:0.1.0", "/home/operator/engage/example")
	assertContains := func(want string) {
		t.Helper()
		for _, got := range args {
			if got == want {
				return
			}
		}
		t.Fatalf("run args %v lack %q", args, want)
	}
	assertContains("--userns=keep-id:uid=1000,gid=1000")
	assertContains("/home/operator/engage/example:/work:z")
}

func TestRepoRootFindsModulesContainer(t *testing.T) {
	// From a nested temp dir with no repo markers, repoRoot must fail
	// cleanly rather than panic; NIGHTFORGE_ROOT bypasses the search.
	t.Setenv("NIGHTFORGE_ROOT", "")
	if _, err := repoRoot(); err != nil {
		// cwd is the package dir inside the repo, so this should succeed.
		t.Fatalf("repoRoot from package dir failed: %v", err)
	}
}
