package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWritePrivateReplacesSymlinkAndMode(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	_ = os.WriteFile(victim, []byte("keep"), 0o644)
	link := filepath.Join(dir, "latest.json")
	if err := os.Symlink(victim, link); err != nil {
		t.Skip(err)
	}
	if err := writePrivate(link, []byte("report")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(victim); string(b) != "keep" {
		t.Error("write followed the symlink")
	}
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink != 0 || fi.Mode().Perm() != 0o600 {
		t.Errorf("report is not a private regular file: %v %v", fi.Mode(), err)
	}
}
