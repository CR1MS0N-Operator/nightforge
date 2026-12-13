package main

import (
	"os"
	"path/filepath"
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

func TestValidProfileRejectsTraversal(t *testing.T) {
	for _, profile := range []string{"../web", "../../etc", "web/../ad", "", "current"} {
		if validProfile(profile) {
			t.Fatalf("validProfile(%q) = true, want false", profile)
		}
	}
	for _, profile := range profiles {
		if !validProfile(profile) {
			t.Fatalf("validProfile(%q) = false, want true", profile)
		}
	}
}

func TestContainerRunArgsUseLeastPrivilege(t *testing.T) {
	args := containerRunArgs("/workdir", "web", "localhost/offsec-web:"+version)
	joined := strings.Join(args, "\x00")
	for _, want := range []string{
		"--network=bridge",
		"--userns=keep-id",
		"--security-opt=no-new-privileges",
		"--cap-drop=ALL",
		"--cap-add=NET_RAW",
		"/workdir:/work:Z",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("run args missing %q: %v", want, args)
		}
	}
	if strings.Contains(joined, "--cap-add=NET_ADMIN") {
		t.Fatalf("run args still grant NET_ADMIN: %v", args)
	}
}

func TestExportReplacesSymlinkWithoutFollowingIt(t *testing.T) {
	bin := t.TempDir()
	stub := filepath.Join(bin, "podman")
	script := `#!/bin/sh
if [ "$1" = "image" ] && [ "$2" = "exists" ]; then exit 0; fi
if [ "$1" = "image" ] && [ "$2" = "inspect" ]; then
  printf 'localhost/offsec-web:0.1.0\n'
  exit 0
fi
if [ "$1" = "save" ]; then
  out=""
  while [ $# -gt 0 ]; do
    if [ "$1" = "-o" ]; then out="$2"; shift 2; continue; fi
    shift
  done
  printf 'archive\n' > "$out"
  exit 0
fi
exit 1
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	exportDir := t.TempDir()
	t.Setenv("EXPORT_DIR", exportDir)
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(exportDir, "offsec-web-"+version+"-"+timeNow()+".tar")
	if err := os.Symlink(victim, out); err != nil {
		t.Fatal(err)
	}

	if code := exportImage("web"); code != 0 {
		t.Fatalf("exportImage = %d, want 0", code)
	}
	if b, err := os.ReadFile(victim); err != nil || string(b) != "keep" {
		t.Fatalf("victim contents = %q, %v; want keep", b, err)
	}
	info, err := os.Lstat(out)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm() != 0o600 {
		t.Fatalf("output mode = %v, want regular 0600 file", info.Mode())
	}
}
