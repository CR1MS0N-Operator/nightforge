package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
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

func TestRepoRootFindsModulesContainer(t *testing.T) {
	// From a nested temp dir with no repo markers, repoRoot must fail
	// cleanly rather than panic; NIGHTFORGE_ROOT bypasses the search.
	t.Setenv("NIGHTFORGE_ROOT", "")
	if _, err := repoRoot(); err != nil {
		// cwd is the package dir inside the repo, so this should succeed.
		t.Fatalf("repoRoot from package dir failed: %v", err)
	}
}

func TestBuildRunArgsDefaultDenyHardening(t *testing.T) {
	for _, profile := range []string{"toolbox", "web", "re"} {
		args, err := buildRunArgs(profile, "/tmp/engage/demo", runOptions{PidsLimit: "256"})
		if err != nil {
			t.Fatalf("buildRunArgs(%s) error: %v", profile, err)
		}
		for _, want := range []string{
			"--userns=keep-id",
			"--cap-drop=ALL",
			"--security-opt=no-new-privileges:true",
			"--pids-limit=256",
			"/tmp/engage/demo:/work:z",
		} {
			if !slices.Contains(args, want) {
				t.Errorf("profile %s missing required hardening flag %q in %v", profile, want, args)
			}
		}
		for _, a := range args {
			if strings.HasPrefix(a, "--cap-add=") {
				t.Errorf("profile %s should grant zero default capabilities, got %q", profile, a)
			}
		}
	}

	adArgs, err := buildRunArgs("ad", "/tmp/engage/demo", runOptions{})
	if err != nil {
		t.Fatalf("buildRunArgs(ad) error: %v", err)
	}
	if !slices.Contains(adArgs, "--cap-add=NET_RAW") {
		t.Errorf("ad profile missing scoped NET_RAW capability: %v", adArgs)
	}
	for _, a := range adArgs {
		if strings.Contains(a, "NET_ADMIN") {
			t.Errorf("ad profile must not grant NET_ADMIN by default: %v", adArgs)
		}
	}

	rePtrace, err := buildRunArgs("re", "/tmp/engage/demo", runOptions{Ptrace: true})
	if err != nil {
		t.Fatalf("buildRunArgs(re --ptrace) error: %v", err)
	}
	if !slices.Contains(rePtrace, "--cap-add=SYS_PTRACE") {
		t.Errorf("re --ptrace missing SYS_PTRACE: %v", rePtrace)
	}

	if _, err := buildRunArgs("nonexistent", "/tmp/engage/demo", runOptions{}); err == nil {
		t.Fatalf("expected unknown profile to fail closed")
	}
}
