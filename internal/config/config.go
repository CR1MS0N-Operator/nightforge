// Package config provides TETHER harness control plane configuration.
package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
)

// dataDirEnv is shared with scripts/harness/.
const dataDirEnv = "NIGHTFORGE_DATA_DIR"

// Config holds TETHER harness control plane configuration.
type Config struct {
	ListenAddr string `json:"listen_addr"`
	DataDir    string `json:"data_dir"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		ListenAddr: "127.0.0.1:9191",
		DataDir:    defaultDataDir(home),
	}
}

func defaultDataDir(home string) string {
	if dir := os.Getenv(dataDirEnv); dir != "" {
		return dir
	}
	if home == "" {
		return "data"
	}
	return filepath.Join(home, "nightforge", "data")
}

// Load reads configuration from ~/.config/tether/config.json,
// falling back to defaults for missing fields.
func Load() *Config {
	cfg := DefaultConfig()

	home, _ := os.UserHomeDir()
	configPath := filepath.Join(home, ".config", "tether", "config.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("config: using defaults (no config file at %s)", configPath)
		return cfg
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		log.Printf("config: parse error, using defaults: %v", err)
		return cfg
	}
	if dir := os.Getenv(dataDirEnv); dir != "" {
		cfg.DataDir = dir
	}

	log.Printf("config: loaded from %s", configPath)
	return cfg
}
