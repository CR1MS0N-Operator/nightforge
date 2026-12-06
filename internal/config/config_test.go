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
