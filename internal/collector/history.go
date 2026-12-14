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
// Older builds hardcoded a checkout-specific path, so snapshots could be
// written into a directory tree that was never read back.
// NIGHTFORGE_DATA_DIR overrides the default, matching the convention already
// used by the shell scripts in scripts/harness/.
//
// Resolved per call, not at package init: the environment must be honoured
// whenever it is set, not only when the process started.
func historyDir() string {
	return filepath.Join(nfDataDir(), "history")
}

var historyMu sync.Mutex

const (
	maxHistoryLinesPerFile = 1000
	maxHistoryPoints       = 10000
)

// GetHistory returns history points for the last N days.
// If days is 0 or negative, returns all available history.
func GetHistory(days int) []model.HistoryPoint {
	historyMu.Lock()
	defer historyMu.Unlock()

	if err := os.MkdirAll(historyDir(), 0700); err != nil {
		return nil
	}

	entries, err := os.ReadDir(historyDir())
	if err != nil {
		return nil
	}

	cutoff := time.Now().AddDate(0, 0, -days)
	var result []model.HistoryPoint

	// os.ReadDir returns lexical order, and health-YYYY-MM-DD.jsonl sorts by
	// date. Walk newest-first so the global response cap drops older history
	// rather than silently dropping the current data.
	for i := len(entries) - 1; i >= 0 && len(result) < maxHistoryPoints; i-- {
		e := entries[i]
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

		path := filepath.Join(historyDir(), e.Name())
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		stat, err := f.Stat()
		if err != nil {
			f.Close()
			continue
		}

		linesRead := 0
		_ = scanLogFileTail(f, stat.Size(), func(line string) bool {
			linesRead++
			line = strings.TrimSpace(line)
			if line != "" && len(result) < maxHistoryPoints {
				var pt model.HistoryPoint
				if err := json.Unmarshal([]byte(line), &pt); err == nil {
					result = append(result, pt)
				}
			}
			return linesRead < maxHistoryLinesPerFile && len(result) < maxHistoryPoints
		})
		f.Close()
	}

	// Sort chronologically
	sort.Slice(result, func(i, j int) bool {
		return result[i].Timestamp < result[j].Timestamp
	})

	return result
}
