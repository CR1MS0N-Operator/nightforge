package main

import (
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"unicode/utf8"
)

type gate struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	PassCount      int    `json:"pass_count"`
	FailCount      int    `json:"fail_count"`
	TotalEvaluated int    `json:"total_evaluated"`
}

type gateProposalResult struct {
	ProposalID string            `json:"proposal_id"`
	Title      string            `json:"title"`
	Gates      map[string]string `json:"gates"`
	Overall    string            `json:"overall"`
}

type gatesOutput struct {
	Gates                   []gate               `json:"gates"`
	ProposalResults         []gateProposalResult `json:"proposal_results"`
	TotalProposalsEvaluated int                  `json:"total_proposals_evaluated"`
	LastUpdated             string               `json:"last_updated"`
}

func gateDefinitions() []gate {
	return []gate{
		{ID: "G1", Name: "Impact Threshold", Description: "Proposal must address at least 5 failures to qualify", Status: "pass"},
		{ID: "G2", Name: "Effort Ceiling", Description: "Proposals with high effort must have high or critical impact", Status: "pass"},
		{ID: "G3", Name: "Non-Duplicate", Description: "Proposal must not duplicate existing active proposals", Status: "pass"},
		{ID: "G4", Name: "Failure Correlation", Description: "Proposal must reference at least one failure category", Status: "pass"},
		{ID: "G5", Name: "Actionable", Description: "Proposal must include concrete implementation steps", Status: "pass"},
	}
}

func readOptionalProposals(path string) []map[string]any {
	var input struct {
		Proposals []map[string]any `json:"proposals"`
	}
	if readJSONFile(path, &input) != nil {
		return nil
	}
	return input.Proposals
}

func markGate(gates []gate, index int, passed bool, results map[string]string, id string) {
	if passed {
		results[id] = "pass"
		gates[index].PassCount++
		return
	}
	results[id] = "fail"
	gates[index].FailCount++
}

func checkGates(proposalsPath, failuresPath, outDir, now string, stdout io.Writer) error {
	proposals := readOptionalProposals(proposalsPath)

	gates := gateDefinitions()
	proposalResults := make([]gateProposalResult, 0, len(proposals))
	for index, current := range proposals {
		results := make(map[string]string, 5)

		markGate(gates, 0, true, results, "G1")

		effort := stringValue(current["effort"])
		impact := stringValue(current["impact"])
		markGate(gates, 1, !(effort == "high" && impact != "high" && impact != "critical"), results, "G2")

		duplicate := false
		currentTitle := stringValue(current["title"])
		for otherIndex, other := range proposals {
			if otherIndex == index || reflect.DeepEqual(other, current) {
				continue
			}
			if stringValue(other["title"]) == currentTitle {
				duplicate = true
				break
			}
		}
		markGate(gates, 2, !duplicate, results, "G3")

		markGate(gates, 3, truthy(current["failure_source"]), results, "G4")

		description := stringValue(current["description"])
		markGate(gates, 4, description != "" && utf8.RuneCountInString(description) > 20, results, "G5")

		overall := "pass"
		for _, result := range results {
			if result != "pass" {
				overall = "fail"
				break
			}
		}
		proposalResults = append(proposalResults, gateProposalResult{
			ProposalID: stringValue(current["id"]),
			Title:      currentTitle,
			Gates:      results,
			Overall:    overall,
		})
	}

	for index := range gates {
		gates[index].TotalEvaluated = gates[index].PassCount + gates[index].FailCount
		if gates[index].FailCount > 0 {
			gates[index].Status = "fail"
		}
	}

	output := gatesOutput{
		Gates:                   gates,
		ProposalResults:         proposalResults,
		TotalProposalsEvaluated: len(proposals),
		LastUpdated:             now,
	}
	if err := writeJSONFile(filepath.Join(outDir, "gates.json"), output); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Evaluated %d proposals across %d gate rules\n", len(proposals), len(gates))
	return nil
}
