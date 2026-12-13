// Package config provides TETHER harness control plane configuration.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// dataDirEnv is shared with scripts/harness/.
const dataDirEnv = "NIGHTFORGE_DATA_DIR"

// minTokenLen is the shortest bearer token accepted from the token file.
const minTokenLen = 32

// Config holds TETHER harness control plane configuration.
type Config struct {
	ListenAddr string `json:"listen_addr"`
	DataDir    string `json:"data_dir"`
	// TokenFile holds the per-install bearer token. It is required when
	// ListenAddr is not loopback and must not be readable by group or others.
	TokenFile string `json:"token_file"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		ListenAddr: "127.0.0.1:9191",
		DataDir:    defaultDataDir(home),
		TokenFile:  filepath.Join(home, ".config", "tether", "token"),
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

// IsLoopbackListenAddr reports whether addr binds only a loopback interface.
// An empty host (":9191") binds every interface and is not loopback.
func IsLoopbackListenAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ResolveToken reads the bearer token from TokenFile. A missing file is only
// allowed when ListenAddr is loopback; a present file must be a regular file
// with no group/other permissions holding at least minTokenLen characters.
func (c *Config) ResolveToken() (string, error) {
	loopback := IsLoopbackListenAddr(c.ListenAddr)
	if c.TokenFile == "" {
		if loopback {
			return "", nil
		}
		return "", fmt.Errorf("listen_addr %q is not loopback and no token_file is configured", c.ListenAddr)
	}

	info, err := os.Stat(c.TokenFile)
	if errors.Is(err, fs.ErrNotExist) {
		if loopback {
			return "", nil
		}
		return "", fmt.Errorf("listen_addr %q is not loopback; create a bearer token with mode 0600 at %s", c.ListenAddr, c.TokenFile)
	}
	if err != nil {
		return "", fmt.Errorf("token file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("token file %s is not a regular file", c.TokenFile)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return "", fmt.Errorf("token file %s has mode %04o; it must not be accessible by group or others (chmod 600)", c.TokenFile, perm)
	}

	data, err := os.ReadFile(c.TokenFile)
	if err != nil {
		return "", fmt.Errorf("token file: %w", err)
	}
	token := strings.TrimSpace(string(data))
	if len(token) < minTokenLen {
		return "", fmt.Errorf("token file %s must hold at least %d characters", c.TokenFile, minTokenLen)
	}
	for _, ch := range token {
		if ch <= ' ' || ch > '~' {
			return "", fmt.Errorf("token file %s must hold a single token of printable ASCII without spaces or line breaks", c.TokenFile)
		}
	}
	return token, nil
}
