package main

import (
	"fmt"
	"io"
	"path/filepath"
)

type proposal struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Category      string `json:"category"`
	Impact        string `json:"impact"`
	Effort        string `json:"effort"`
	Status        string `json:"status"`
	FailureSource string `json:"failure_source"`
}

type proposalsOutput struct {
	Proposals      []proposal `json:"proposals"`
	TotalProposals int        `json:"total_proposals"`
	LastUpdated    string     `json:"last_updated"`
}

type proposalFailureInput struct {
	Categories    []failureCategory `json:"categories"`
	TotalFailures int               `json:"total_failures"`
}

func writeProposals(failuresPath, outDir, now string, stdout io.Writer) error {
	var input proposalFailureInput
	if err := readJSONFile(failuresPath, &input); err != nil {
		return err
	}

	categories := make(map[string]failureCategory, len(input.Categories))
	for _, category := range input.Categories {
		categories[category.ID] = category
	}

	proposals := make([]proposal, 0)
	if category, ok := categories["tool_error"]; ok && category.Count > 5 {
		proposals = append(proposals, proposal{
			ID:            "P1",
			Title:         "Reduce Tool Execution Errors",
			Description:   fmt.Sprintf("Tool execution errors account for %d failures. Consider adding retry logic, timeout handling, and better error reporting.", category.Count),
			Category:      "reliability",
			Impact:        "high",
			Effort:        "medium",
			Status:        "pending",
			FailureSource: "tool_error",
		})
	}
	if category, ok := categories["api_error"]; ok && category.Count > 0 {
		proposals = append(proposals, proposal{
			ID:            "P2",
			Title:         "API Provider Error Handling",
			Description:   fmt.Sprintf("API/provider errors account for %d failures. Consider provider fallback and automatic retry on rate limits.", category.Count),
			Category:      "reliability",
			Impact:        "high",
			Effort:        "medium",
			Status:        "pending",
			FailureSource: "api_error",
		})
	}
	if category, ok := categories["timeout"]; ok && category.Count > 0 {
		proposals = append(proposals, proposal{
			ID:            "P3",
			Title:         "Increase Timeout Thresholds",
			Description:   fmt.Sprintf("Timeouts account for %d failures. Consider increasing default timeouts for long-running operations.", category.Count),
			Category:      "performance",
			Impact:        "medium",
			Effort:        "low",
			Status:        "pending",
			FailureSource: "timeout",
		})
	}
	if category, ok := categories["stop_reason_error"]; ok && category.Count > 3 {
		proposals = append(proposals, proposal{
			ID:            "P4",
			Title:         "Session Recovery on Error",
			Description:   fmt.Sprintf("%d sessions terminated by error. Implement session checkpoint and recovery mechanism.", category.Count),
			Category:      "reliability",
			Impact:        "high",
			Effort:        "high",
			Status:        "pending",
			FailureSource: "stop_reason_error",
		})
	}
	if input.TotalFailures > 50 {
		proposals = append(proposals, proposal{
			ID:            "P5",
			Title:         "Proactive Failure Monitoring",
			Description:   fmt.Sprintf("Total failures (%d) exceed threshold. Set up alerting when failure rate exceeds 10%% of sessions.", input.TotalFailures),
			Category:      "monitoring",
			Impact:        "medium",
			Effort:        "low",
			Status:        "pending",
			FailureSource: "all",
		})
	}

	output := proposalsOutput{
		Proposals:      proposals,
		TotalProposals: len(proposals),
		LastUpdated:    now,
	}
	if err := writeJSONFile(filepath.Join(outDir, "proposals.json"), output); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Generated %d proposals from %d failures\n", len(proposals), input.TotalFailures)
	return nil
}
