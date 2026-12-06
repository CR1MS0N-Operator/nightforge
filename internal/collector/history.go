package collector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// historyDir returns the directory holding time-series health snapshots.
//
// The repository lives at ~/Projects/nightforge on this workstation;
// ~/Github/nightforge does not exist, so the old hardcoded path resolved to
// nothing and every snapshot was written into a directory tree that was
// never read back. NIGHTFORGE_DATA_DIR overrides it, matching the
// convention already used by the shell scripts in scripts/harness/.
//
// Resolved per call, not at package init: the environment must be honoured
// whenever it is set, not only when the process started.
func historyDir() string {
	return filepath.Join(nfDataDir(), "history")
}

var historyMu sync.Mutex

// GetHistory returns history points for the last N days.
// If days is 0 or negative, returns all available history.
func GetHistory(days int) []model.HistoryPoint {
	historyMu.Lock()
	defer historyMu.Unlock()

	if err := os.MkdirAll(historyDir(), 0755); err != nil {
		return nil
	}

	entries, err := os.ReadDir(historyDir())
	if err != nil {
		return nil
	}

	cutoff := time.Now().AddDate(0, 0, -days)
	var result []model.HistoryPoint

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}

		// Parse date from filename: health-YYYY-MM-DD.jsonl
		if days > 0 {
			dateStr := strings.TrimPrefix(strings.TrimSuffix(e.Name(), ".jsonl"), "health-")
			t, err := time.Parse("2006-01-02", dateStr)
			if err != nil || t.Before(cutoff) {
				continue
			}
		}

		data, err := os.ReadFile(filepath.Join(historyDir(), e.Name()))
		if err != nil {
			continue
		}

		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var pt model.HistoryPoint
			if err := json.Unmarshal([]byte(line), &pt); err != nil {
				continue
			}
			result = append(result, pt)
		}
	}

	// Sort chronologically
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp < result[j].Timestamp
	})

	return result
}
