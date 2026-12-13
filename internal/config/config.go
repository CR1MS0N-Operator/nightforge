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
	ListenAddr string         `json:"listen_addr"`
	DataDir    string         `json:"data_dir"`
	Herdr      HerdrConfig    `json:"herdr"`
	Langfuse   LangfuseConfig `json:"langfuse"`
	Agents     []AgentConfig  `json:"agents"`
	Notify     NotifyConfig   `json:"notify"`
}

// HerdrConfig holds herdr terminal runtime connection settings.
type HerdrConfig struct {
	SocketPath string `json:"socket_path"`
	Enabled    bool   `json:"enabled"`
}

// LangfuseConfig holds Langfuse tracing connection settings.
type LangfuseConfig struct {
	OTLPEndpoint string `json:"otlp_endpoint"`
	Enabled      bool   `json:"enabled"`
}

// AgentConfig defines a known agent for service discovery.
type AgentConfig struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Type    string `json:"type"` // "hermes", "omp", "pi", "subagent"
}

// NotifyConfig controls notification behavior.
type NotifyConfig struct {
	Enabled bool   `json:"enabled"`
	Method  string `json:"method"` // "desktop", "log", "both"
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		ListenAddr: "127.0.0.1:9191",
		DataDir:    defaultDataDir(home),
		Herdr: HerdrConfig{
			SocketPath: filepath.Join(home, ".local", "share", "herdr", "herdr.sock"),
			Enabled:    true,
		},
		Langfuse: LangfuseConfig{
			// The canonical Langfuse on this workstation. The duplicate in
			// 10-layer-stack/observability-stack and its OTel Collector on
			// :31744 were retired 2026-10-19 (bead nightforge-aaj).
			OTLPEndpoint: "http://127.0.0.1:50598",
			Enabled:      false,
		},
		Agents: []AgentConfig{
			{Name: "hermes", Command: "hermes", Type: "hermes"},
			{Name: "omp", Command: "omp", Type: "omp"},
			{Name: "pi", Command: "pi", Type: "pi"},
		},
		Notify: NotifyConfig{
			Enabled: true,
			Method:  "desktop",
		},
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
	parent := filepath.Dir(configPath)
	parentInfo, err := os.Stat(parent)
	if err != nil {
		return err
	}
	if !parentInfo.IsDir() || parentInfo.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("config directory permissions are not owner-only: %s", parent)
	}
	return nil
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
