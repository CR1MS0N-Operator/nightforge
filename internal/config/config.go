// Package config provides TETHER harness control plane configuration.
package config

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
	if dir := strings.TrimSpace(os.Getenv(dataDirEnv)); dir != "" {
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

	if err := validatePrivateConfigFile(configPath); err != nil {
		log.Printf("config: using defaults (%v)", err)
		return cfg
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		log.Printf("config: using defaults (no config file at %s)", configPath)
		return cfg
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		log.Printf("config: parse error, using defaults: %v", err)
		return cfg
	}
	if dir := strings.TrimSpace(os.Getenv(dataDirEnv)); dir != "" {
		cfg.DataDir = dir
	}
	if strings.TrimSpace(cfg.DataDir) == "" {
		cfg.DataDir = defaultDataDir(home)
	}

	log.Printf("config: loaded from %s", configPath)
	return cfg
}

// validatePrivateConfigFile fails closed when the control-plane config can be
// read or replaced by another local user. The config chooses the data tree and
// listen address, so it is integrity-sensitive even though it must not contain
// secrets.
func validatePrivateConfigFile(configPath string) error {
	info, err := os.Lstat(configPath)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("config file is not a regular file: %s", configPath)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("config file permissions are not owner-only: %s", configPath)
	}
	return validateConfigDirectoryChain(filepath.Dir(configPath))
}

// validateConfigDirectoryChain rejects every ancestor another local user can
// use to rename or replace the config directory. Read/execute bits are not a
// exposure while the file itself is owner-only; write bits are the integrity
// boundary. Sticky directories such as /tmp already prevent one user from
// renaming another user's entries.
func validateConfigDirectoryChain(dir string) error {
	for {
		info, err := os.Stat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("config path ancestor is not a directory: %s", dir)
		}
		perm := info.Mode().Perm()
		if perm&0o022 != 0 && info.Mode()&os.ModeSticky == 0 {
			return fmt.Errorf("config directory ancestor is writable by another local user: %s", dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// ValidateListenAddr requires an explicit loopback host:port pair. TETHER is
// an unauthenticated local control plane; empty hosts, wildcard addresses,
// non-loopback IPs, and malformed ports are all unsafe bindings.
func ValidateListenAddr(addr string) error {
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen address must be exact host:port: %w", err)
	}
	if host == "" || strings.TrimSpace(host) != host || portText == "" {
		return fmt.Errorf("listen address must include a non-empty exact host and port")
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("listen port must be numeric and between 1 and 65535")
	}
	if host == "localhost" {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("listen host must be localhost or a loopback IP")
	}
	return nil
}
