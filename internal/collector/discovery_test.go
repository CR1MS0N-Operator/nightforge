package collector

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDefaultLangfuseEndpointIsCanonical guards the 2026-10-19 fix
// (bead nightforge-aaj): discovery must probe the canonical Langfuse on
// :50598. It used to probe the retired OTel Collector on :31744, so it
// reported "disconnected" while the live instance was reachable. This checks
// endpoint resolution without depending on a live service.
func TestDefaultLangfuseEndpointIsCanonical(t *testing.T) {
	if DefaultLangfuseEndpoint != "http://127.0.0.1:50598" {
		t.Errorf("DefaultLangfuseEndpoint = %q, want http://127.0.0.1:50598", DefaultLangfuseEndpoint)
	}

	host, port, err := hostPort(DefaultLangfuseEndpoint)
	if err != nil {
		t.Fatalf("hostPort(DefaultLangfuseEndpoint) error: %v", err)
	}
	if host != "127.0.0.1" || port != "50598" {
		t.Errorf("hostPort(DefaultLangfuseEndpoint) = (%q, %q), want (127.0.0.1, 50598)", host, port)
	}
}

// TestHostPort covers the endpoint shapes a configured Langfuse endpoint can
// take. A port is required: without one there is nothing to dial.
func TestHostPort(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		wantHost string
		wantPort string
		wantErr  bool
	}{
		{"http url", "http://127.0.0.1:50598", "127.0.0.1", "50598", false},
		{"https url", "https://127.0.0.1:50598", "127.0.0.1", "50598", false},
		{"bare host port", "127.0.0.1:50598", "127.0.0.1", "50598", false},
		{"url with path", "http://127.0.0.1:50598/api/public/otel", "127.0.0.1", "50598", false},
		{"url with trailing slash", "http://127.0.0.1:50598/", "127.0.0.1", "50598", false},
		{"missing port", "http://127.0.0.1", "", "", true},
		{"empty port", "http://127.0.0.1:", "", "", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			host, port, err := hostPort(c.in)
			if c.wantErr {
				if err == nil {
					t.Fatalf("hostPort(%q) = (%q, %q, nil), want an error", c.in, host, port)
				}
				return
			}
			if err != nil {
				t.Fatalf("hostPort(%q) error: %v", c.in, err)
			}
			if host != c.wantHost || port != c.wantPort {
				t.Errorf("hostPort(%q) = (%q, %q), want (%q, %q)", c.in, host, port, c.wantHost, c.wantPort)
			}
		})
	}
}

func TestFindBinaryUsesPATHNotWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(bin, "nf-test-agent")
	if err := os.WriteFile(real, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	// A non-executable namesake in the working directory is not command
	// discovery. Only the executable in PATH may resolve.
	if err := os.WriteFile(filepath.Join(dir, "nf-test-agent"), []byte("planted"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := findBinary("nf-test-agent")
	if err != nil {
		t.Fatalf("findBinary PATH executable: %v", err)
	}
	if got != real {
		t.Fatalf("findBinary = %q, want %q", got, real)
	}
}

func TestFindBinaryRejectsNonExecutableExactPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agent")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := findBinary(path); err == nil {
		t.Fatal("findBinary accepted a non-executable exact path")
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := findBinary(path); err != nil || got != path {
		t.Fatalf("findBinary executable exact path = %q, %v; want %q, nil", got, err, path)
	}
}
