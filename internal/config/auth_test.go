package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadOrCreateAuthTokenCreatesOwnerOnlyToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tether", "dashboard-token")

	token, err := loadOrCreateAuthToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < minAuthTokenLength {
		t.Fatalf("token length = %d, want at least %d", len(token), minAuthTokenLength)
	}
	again, err := loadOrCreateAuthToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if again != token {
		t.Fatal("second load did not return the persisted token")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("token mode = %04o, want 0600", got)
	}
	dirInfo, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if got := dirInfo.Mode().Perm(); got != 0o700 {
		t.Fatalf("token dir mode = %04o, want 0700", got)
	}
}

func TestReadAuthTokenRotatesLoosePermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboard-token")
	exposed := strings.Repeat("a", minAuthTokenLength)
	if err := os.WriteFile(path, []byte(exposed+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := loadOrCreateAuthToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if got == exposed {
		t.Fatal("group/world-readable token was not rotated")
	}
	again, err := loadOrCreateAuthToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if again != got {
		t.Fatal("rotated token was not persisted")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("token mode = %04o, want 0600", mode)
	}
}

func TestReadAuthTokenTightensRestrictivePermissionsWithoutRotation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboard-token")
	token := strings.Repeat("a", minAuthTokenLength)
	if err := os.WriteFile(path, []byte(token+"\n"), 0o400); err != nil {
		t.Fatal(err)
	}

	got, err := loadOrCreateAuthToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != token {
		t.Fatalf("token = %q, want %q", got, token)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Fatalf("token mode = %04o, want 0600", mode)
	}
}

func TestReadAuthTokenRejectsShortToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dashboard-token")
	if err := os.WriteFile(path, []byte("short\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadOrCreateAuthToken(path); err == nil {
		t.Fatal("short token accepted")
	}
}
