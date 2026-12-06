package collector

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// taskLogs maps task display names to their log files.
var taskLogs = []struct {
	Name, File string
}{
	{Name: "ext-update-monitor", File: "ext-update.log"},
	{Name: "system-health", File: "system-health.log"},
	{Name: "file-org", File: "file-org.log"},
	{Name: "port-monitor", File: "port-monitor.log"},
}

// timestampRE matches [YYYY-MM-DD HH:MM:SS] patterns.
var timestampRE = regexp.MustCompile(`\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})\]`)

// GetTasks reads each log file and determines last run time and status.
// Status is determined by scanning the last portion of the log for indicators:
//
//	"ok" — no errors, task completed normally
//	"action needed" — warnings or updates available
//	"has errors" — error lines found
//	"unknown" — couldn't determine
func GetTasks() []model.Task {
	var tasks []model.Task

	for _, tl := range taskLogs {
		path := filepath.Join(logsDir, tl.File)
		task := model.Task{
			Name:    tl.Name,
			LastRun: "never",
			Status:  "unknown",
		}

		f, err := os.Open(path)
		if err != nil {
			tasks = append(tasks, task)
			continue
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			tasks = append(tasks, task)
			continue
		}

		hasError := false
		hasWarning := false
		allOK := false
		scanned := 0
		foundCompletion := false

		// Scan backward only until the latest completion marker and the 50
		// lines needed for status have both been seen. If no completion marker
		// exists, the scan reaches the start of the file exactly as before.
		scanErr := scanLinesBackward(f, info.Size(), func(line string) bool {
			scanned++
			trimmed := strings.TrimSpace(line)

			if !foundCompletion && strings.Contains(trimmed, "— Complete") {
				task.LastRun = trimmed
				foundCompletion = true
			}

			if scanned <= 50 {
				if strings.Contains(trimmed, "Error") ||
					strings.Contains(trimmed, "FAILED") ||
					strings.Contains(trimmed, "error") {
					hasError = true
				}
				if strings.Contains(trimmed, "⚠") ||
					strings.Contains(trimmed, "Updates available") ||
					strings.Contains(trimmed, "outdated") {
					hasWarning = true
				}
				if strings.Contains(trimmed, "up to date") ||
					strings.Contains(trimmed, "No port changes") {
					allOK = true
				}
			}

			return !(foundCompletion && scanned >= 50)
		})
		f.Close()
		if scanErr != nil || scanned == 0 {
			tasks = append(tasks, task)
			continue
		}

		switch {
		case hasError:
			task.Status = "has errors"
		case hasWarning:
			task.Status = "action needed"
		case allOK:
			task.Status = "ok"
		default:
			task.Status = "unknown"
		}

		tasks = append(tasks, task)
	}

	return tasks
}
