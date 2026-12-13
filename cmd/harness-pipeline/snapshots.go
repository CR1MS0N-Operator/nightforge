package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func readLogObject(path string) (map[string]any, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var object map[string]any
	if err := json.Unmarshal(contents, &object); err != nil {
		return nil, err
	}
	if object == nil {
		object = make(map[string]any)
	}
	return object, nil
}

func objectSlice(object map[string]any, key string) []any {
	items := sliceValue(object[key])
	if items == nil {
		return []any{}
	}
	return items
}

func snapshotLogPath(snapshotDir string) string {
	return filepath.Join(snapshotDir, "snapshot-log.json")
}

func appendSnapshot(timestamp, label, name, snapshotDir string, stdout io.Writer) error {
	path := snapshotLogPath(snapshotDir)
	log, err := readLogObject(path)
	if err != nil {
		log = map[string]any{
			"snapshots": []any{},
			"rollbacks": []any{},
		}
	}

	snapshots := append(objectSlice(log, "snapshots"), map[string]any{
		"name":      name,
		"timestamp": timestamp,
		"label":     label,
		"type":      "snapshot",
	})
	log["snapshots"] = snapshots
	if _, exists := log["rollbacks"]; !exists {
		log["rollbacks"] = []any{}
	}

	if err := writeJSONFile(path, log); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Snapshot %s recorded\n", name)
	return nil
}

func appendRollback(snapshot, reason, timestamp, logPath string, stdout io.Writer) error {
	log, err := readLogObject(logPath)
	if err != nil {
		return err
	}

	rollbacks := append(objectSlice(log, "rollbacks"), map[string]any{
		"snapshot":  snapshot,
		"timestamp": timestamp,
		"reason":    reason,
	})
	log["rollbacks"] = rollbacks
	if _, exists := log["snapshots"]; !exists {
		log["snapshots"] = []any{}
	}

	if err := writeJSONFile(logPath, log); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Rollback to %s recorded\n", snapshot)
	return nil
}

func listSnapshots(logPath string, stdout io.Writer) error {
	log, err := readLogObject(logPath)
	if err != nil {
		return nil
	}

	for _, item := range objectSlice(log, "snapshots") {
		entry := mapValue(item)
		if entry == nil {
			continue
		}
		timestamp := stringValue(entry["timestamp"])
		if len(timestamp) > 19 {
			timestamp = timestamp[:19]
		}
		fmt.Fprintf(stdout, "  %v  (%v)  %s\n", entry["name"], entry["label"], timestamp)
	}
	return nil
}
