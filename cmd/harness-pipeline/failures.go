package main

import (
	"fmt"
	"io"
	"path/filepath"
)

type failureRecord struct {
	SessionID    any    `json:"session_id"`
	Model        any    `json:"model"`
	Provider     any    `json:"provider"`
	ErrorCount   int    `json:"error_count"`
	StopReason   any    `json:"stop_reason"`
	MessageCount int    `json:"message_count"`
	Category     string `json:"category"`
}

type failureCategory struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Severity string `json:"severity"`
	Count    int    `json:"count"`
}

type failuresOutput struct {
	Failures      []failureRecord   `json:"failures"`
	Categories    []failureCategory `json:"categories"`
	TotalFailures int               `json:"total_failures"`
	LastUpdated   string            `json:"last_updated"`
}

type piCostsInput struct {
	Sessions []map[string]any `json:"sessions"`
}

func failureCategoryDefinitions() []failureCategory {
	return []failureCategory{
		{ID: "tool_error", Label: "Tool Execution Error", Severity: "medium"},
		{ID: "api_error", Label: "API / Provider Error", Severity: "high"},
		{ID: "timeout", Label: "Timeout", Severity: "medium"},
		{ID: "auth_error", Label: "Authentication Error", Severity: "high"},
		{ID: "stop_reason_error", Label: "Session Terminated by Error", Severity: "high"},
		{ID: "unknown", Label: "Unknown Failure", Severity: "low"},
	}
}

func valueOrDefault(object map[string]any, key string, fallback any) any {
	if value, exists := object[key]; exists {
		return value
	}
	return fallback
}

func classifyFailure(errorCount int, stopReason any) string {
	stop := stringValue(stopReason)
	switch {
	case errorCount > 0 && stop == "error":
		return "stop_reason_error"
	case errorCount > 5:
		return "tool_error"
	case errorCount > 0 && stop == "timeout":
		return "timeout"
	case errorCount > 0:
		return "tool_error"
	default:
		return "unknown"
	}
}

func mineFailures(piCostsPath, outDir, now string, stdout io.Writer) error {
	var input piCostsInput
	if err := readJSONFile(piCostsPath, &input); err != nil {
		return err
	}

	categories := failureCategoryDefinitions()
	categoryIndex := make(map[string]int, len(categories))
	for index := range categories {
		categoryIndex[categories[index].ID] = index
	}

	failures := make([]failureRecord, 0)
	for _, session := range input.Sessions {
		errorCount := intValue(session["errors"])
		stopReason := valueOrDefault(session, "last_stop_reason", "")
		if errorCount == 0 && stringValue(stopReason) != "error" {
			continue
		}

		sessionID := session["session_id"]
		if !truthy(sessionID) {
			sessionID = session["session_file"]
		}
		if !truthy(sessionID) {
			sessionID = "unknown"
		}

		category := classifyFailure(errorCount, stopReason)
		failures = append(failures, failureRecord{
			SessionID:    sessionID,
			Model:        valueOrDefault(session, "model", "unknown"),
			Provider:     valueOrDefault(session, "provider", "unknown"),
			ErrorCount:   errorCount,
			StopReason:   stopReason,
			MessageCount: intValue(session["message_count"]),
			Category:     category,
		})
		categories[categoryIndex[category]].Count++
	}

	activeCategories := make([]failureCategory, 0, len(categories))
	for _, category := range categories {
		if category.Count > 0 {
			activeCategories = append(activeCategories, category)
		}
	}

	output := failuresOutput{
		Failures:      failures,
		Categories:    activeCategories,
		TotalFailures: len(failures),
		LastUpdated:   now,
	}
	if err := writeJSONFile(filepath.Join(outDir, "failures.json"), output); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Mined %d failures across %d categories\n", len(failures), len(activeCategories))
	return nil
}
