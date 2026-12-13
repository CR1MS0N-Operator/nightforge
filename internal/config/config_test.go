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
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	customDir := filepath.Join(home, "custom-data")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"data_dir":"`+customDir+`"}`), 0600); err != nil {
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
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	customDir := filepath.Join(home, "custom-data")
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"data_dir":"`+customDir+`"}`), 0600); err != nil {
		t.Fatal(err)
	}

	if got := Load().DataDir; got != envDir {
		t.Errorf("Load().DataDir = %q, want env dir %q", got, envDir)
	}
}

func TestValidateListenAddrAllowsOnlyExactLoopbackHostPort(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:9191", "localhost:9191", "[::1]:9191"} {
		if err := ValidateListenAddr(addr); err != nil {
			t.Errorf("ValidateListenAddr(%q) = %v, want nil", addr, err)
		}
	}
	for _, addr := range []string{
		"", ":9191", "127.0.0.1", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:http",
		"0.0.0.0:9191", "192.0.2.10:9191", "example.com:9191", " localhost:9191",
	} {
		if err := ValidateListenAddr(addr); err == nil {
			t.Errorf("ValidateListenAddr(%q) = nil, want error", addr)
		}
	}
}

func TestLoadFallsBackWhenConfigDataDirBlank(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")

	configDir := filepath.Join(home, ".config", "tether")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"data_dir":"  "}`), 0600); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(home, "nightforge", "data")
	if got := Load().DataDir; got != want {
		t.Errorf("Load().DataDir = %q, want fallback %q", got, want)
	}
}

func writeConfigTestFile(t *testing.T, home, body string, dirMode, fileMode os.FileMode) string {
	t.Helper()
	configDir := filepath.Join(home, ".config", "tether")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(configDir, dirMode); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(configDir, "config.json")
	if err := os.WriteFile(path, []byte(body), fileMode); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadRejectsGroupReadableConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")
	customDir := filepath.Join(home, "custom-data")
	writeConfigTestFile(t, home, `{"data_dir":"`+customDir+`"}`, 0700, 0640)

	want := filepath.Join(home, "nightforge", "data")
	if got := Load().DataDir; got != want {
		t.Errorf("Load().DataDir = %q for permissive config, want default %q", got, want)
	}
}

func TestLoadRejectsGroupWritableConfigDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")
	customDir := filepath.Join(home, "custom-data")
	writeConfigTestFile(t, home, `{"data_dir":"`+customDir+`"}`, 0770, 0600)

	want := filepath.Join(home, "nightforge", "data")
	if got := Load().DataDir; got != want {
		t.Errorf("Load().DataDir = %q for permissive config directory, want default %q", got, want)
	}
}

func TestLoadAcceptsReadableButNotWritableConfigDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")
	customDir := filepath.Join(home, "custom-data")
	writeConfigTestFile(t, home, `{"data_dir":"`+customDir+`"}`, 0755, 0600)

	if got := Load().DataDir; got != customDir {
		t.Errorf("Load().DataDir = %q for non-writable config directory, want %q", got, customDir)
	}
}

func TestLoadRejectsWritableConfigAncestor(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")
	customDir := filepath.Join(home, "custom-data")
	writeConfigTestFile(t, home, `{"data_dir":"`+customDir+`"}`, 0700, 0600)
	configRoot := filepath.Join(home, ".config")
	if err := os.Chmod(configRoot, 0777); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(home, "nightforge", "data")
	if got := Load().DataDir; got != want {
		t.Errorf("Load().DataDir = %q for writable config ancestor, want default %q", got, want)
	}
}

func TestLoadRejectsSymlinkConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NIGHTFORGE_DATA_DIR", "")
	customDir := filepath.Join(home, "custom-data")
	path := writeConfigTestFile(t, home, `{"data_dir":"`+customDir+`"}`, 0700, 0600)
	target := filepath.Join(home, "target-config.json")
	if err := os.Rename(path, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	want := filepath.Join(home, "nightforge", "data")
	if got := Load().DataDir; got != want {
		t.Errorf("Load().DataDir = %q for symlink config, want default %q", got, want)
	}
}
