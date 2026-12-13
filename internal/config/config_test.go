package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfigHonoursDataDirEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NIGHTFORGE_DATA_DIR", dir)

	if got := DefaultConfig().DataDir; got != dir {
		t.Errorf("DefaultConfig().DataDir = %q, want %q", got, dir)
	}
}

func TestLoadUsesConfigDataDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")

	configDir := filepath.Join(home, ".config", "tether")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	customDir := filepath.Join(home, "custom-data")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"data_dir":"`+customDir+`"}`), 0644); err != nil {
		t.Fatal(err)
	}

	if got := Load().DataDir; got != customDir {
		t.Errorf("Load().DataDir = %q, want %q", got, customDir)
	}
}

func TestLoadDataDirEnvOverridesConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	envDir := filepath.Join(home, "env-data")
	t.Setenv("NIGHTFORGE_DATA_DIR", envDir)

	configDir := filepath.Join(home, ".config", "tether")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	customDir := filepath.Join(home, "custom-data")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"data_dir":"`+customDir+`"}`), 0644); err != nil {
		t.Fatal(err)
	}

	if got := Load().DataDir; got != envDir {
		t.Errorf("Load().DataDir = %q, want env dir %q", got, envDir)
	}
}

func TestIsLoopbackListenAddr(t *testing.T) {
	for addr, want := range map[string]bool{
		"127.0.0.1:9191": true,
		"localhost:9191": true,
		"[::1]:9191":     true,
		"127.0.0.2:9191": true,
		":9191":          false,
		"0.0.0.0:9191":   false,
		"[::]:9191":      false,
		"192.0.2.1:9191": false,
		"9191":           false,
	} {
		if got := IsLoopbackListenAddr(addr); got != want {
			t.Errorf("IsLoopbackListenAddr(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestResolveToken(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"
	dir := t.TempDir()
	write := func(name, content string, mode os.FileMode) string {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := write("good", token+"\n", 0o600)
	open := write("open", token, 0o644)
	short := write("short", "short", 0o600)
	multiline := write("multiline", token+"\n"+token+"\n", 0o600)
	spaced := write("spaced", token+" "+token, 0o600)
	missing := filepath.Join(dir, "missing")

	tests := []struct {
		name      string
		addr      string
		tokenFile string
		want      string
		wantErr   bool
	}{
		{name: "loopback without token", addr: "127.0.0.1:9191", tokenFile: missing},
		{name: "loopback no token_file", addr: "127.0.0.1:9191"},
		{name: "loopback with token", addr: "127.0.0.1:9191", tokenFile: good, want: token},
		{name: "loopback world-readable token", addr: "127.0.0.1:9191", tokenFile: open, wantErr: true},
		{name: "non-loopback without token", addr: "0.0.0.0:9191", tokenFile: missing, wantErr: true},
		{name: "all interfaces without token", addr: ":9191", tokenFile: missing, wantErr: true},
		{name: "non-loopback no token_file", addr: "192.0.2.1:9191", wantErr: true},
		{name: "non-loopback world-readable token", addr: "0.0.0.0:9191", tokenFile: open, wantErr: true},
		{name: "non-loopback short token", addr: "0.0.0.0:9191", tokenFile: short, wantErr: true},
		{name: "non-loopback multiline token", addr: "0.0.0.0:9191", tokenFile: multiline, wantErr: true},
		{name: "non-loopback spaced token", addr: "0.0.0.0:9191", tokenFile: spaced, wantErr: true},
		{name: "non-loopback directory token", addr: "0.0.0.0:9191", tokenFile: dir, wantErr: true},
		{name: "non-loopback with token", addr: "0.0.0.0:9191", tokenFile: good, want: token},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{ListenAddr: tt.addr, TokenFile: tt.tokenFile}
			got, err := cfg.ResolveToken()
			if (err != nil) != tt.wantErr {
				t.Fatalf("ResolveToken() err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("ResolveToken() = %q, want %q", got, tt.want)
			}
		})
	}
}
