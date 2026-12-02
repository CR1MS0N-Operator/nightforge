package collector

import (
	"os"
	"path/filepath"
	"sync"
)

// dataDirEnv is the environment variable shared with scripts/harness/.
const dataDirEnv = "NIGHTFORGE_DATA_DIR"

var (
	dataDirMu         sync.RWMutex
	configuredDataDir string
)

// SetDataDir sets the pipeline data directory for this process. An empty
// value restores the environment/default resolution.
func SetDataDir(dir string) {
	dataDirMu.Lock()
	defer dataDirMu.Unlock()
	configuredDataDir = dir
}

// nfDataDir returns the NightForge data directory. NIGHTFORGE_DATA_DIR wins
// to match scripts/harness/; otherwise a configured data_dir (from TETHER
// config) is used before the default location.
func nfDataDir() string {
	if dir := os.Getenv(dataDirEnv); dir != "" {
		return dir
	}
	dataDirMu.RLock()
	configured := configuredDataDir
	dataDirMu.RUnlock()
	if configured != "" {
		return configured
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "data"
	}
	return filepath.Join(home, "nightforge", "data")
}

type pipelinePathSet struct {
	DataDir      string
	Failures     string
	Proposals    string
	Gates        string
	SnapshotsDir string
	SnapshotLog  string
	Tokens       string
	PiCosts      string
}

// pipelinePaths resolves the repo pipeline outputs under the configured data
// directory. These are the files written by scripts/harness/*.
func pipelinePaths() pipelinePathSet {
	dataDir := nfDataDir()
	return pipelinePathSet{
		DataDir:      dataDir,
		Failures:     filepath.Join(dataDir, "failures", "failures.json"),
		Proposals:    filepath.Join(dataDir, "proposals", "proposals.json"),
		Gates:        filepath.Join(dataDir, "gates", "gates.json"),
		SnapshotsDir: filepath.Join(dataDir, "snapshots"),
		SnapshotLog:  filepath.Join(dataDir, "snapshots", "snapshot-log.json"),
		Tokens:       filepath.Join(dataDir, "tokens", "current.json"),
		PiCosts:      filepath.Join(dataDir, "cost", "pi-costs.json"),
	}
}
