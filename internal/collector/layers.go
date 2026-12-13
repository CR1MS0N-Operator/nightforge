package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// layerDef describes a TETHER layer and the repo pipeline files that prove it
// has produced output. Paths are relative to the NIGHTFORGE_DATA_DIR root.
type layerDef struct {
	ID                int
	Name              string
	Description       string
	OutputPaths       []string
	AlwaysImplemented bool
}

var layerDefs = []layerDef{
	{ID: 1, Name: "Config & Architecture", Description: "System configuration and architecture docs", AlwaysImplemented: true},
	{ID: 2, Name: "Documentation", Description: "Project documentation and runbooks", AlwaysImplemented: true},
	{ID: 3, Name: "Templates & Patterns", Description: "Reusable templates and design patterns", AlwaysImplemented: true},
	{ID: 4, Name: "Failure Mining", Description: "L4 failure detection and classification", OutputPaths: []string{"failures/failures.json"}},
	{ID: 5, Name: "Proposal Engine", Description: "L5 proposal generation and ranking", OutputPaths: []string{"proposals/proposals.json"}},
	{ID: 6, Name: "Validation Gates", Description: "L6 pre-apply validation checks", OutputPaths: []string{"gates/gates.json"}},
	{ID: 7, Name: "Versioning & Rollback", Description: "L7 config snapshots and rollback"},
	{ID: 8, Name: "Communication Gateway", Description: "L8 API gateway and cost tracking", OutputPaths: []string{"cost/pi-costs.json", "tokens/current.json"}},
	{ID: 9, Name: "Weight Optimization", Description: "L9 model weight optimization"},
	{ID: 10, Name: "Auto Adaptation", Description: "L10 autonomous adaptation engine"},
}

// GetLayers returns the 10-layer stack status based on repo pipeline outputs.
func GetLayers() []model.Layer {
	layers := make([]model.Layer, 0, len(layerDefs))
	for _, def := range layerDefs {
		layer := model.Layer{
			ID:          def.ID,
			Name:        def.Name,
			Description: def.Description,
			Status:      "implemented",
		}

		if def.AlwaysImplemented {
			layer.LastRun = "never"
			layers = append(layers, layer)
			continue
		}

		if def.ID == 7 {
			layer.Status = "not_implemented"
			if snapshots := getSnapshotMetadata(); len(snapshots) > 0 {
				layer.Status = "implemented"
				layer.LastRun = latestSnapshotTimestamp(snapshots)
			}
			if layer.LastRun == "" {
				layer.LastRun = "never"
			}
			layers = append(layers, layer)
			continue
		}

		layer.Status = "not_implemented"
		for _, rel := range def.OutputPaths {
			path := pipelineFile(rel)
			if !fileExists(path) {
				continue
			}
			layer.Status = "implemented"
			if lastRun := lastRunFromFile(path); lastRun > layer.LastRun {
				layer.LastRun = lastRun
			}
		}
		if layer.LastRun == "" {
			layer.LastRun = "never"
		}

		layers = append(layers, layer)
	}
	return layers
}

func pipelineFile(rel string) string {
	return filepath.Join(nfDataDir(), filepath.FromSlash(rel))
}

// GetFailureReports reads data/failures/failures.json and maps categories (or
// individual failures) into the dashboard contract.
func GetFailureReports() []model.FailureReport {
	paths := pipelinePaths()
	var out failureMinerOutput
	if !readJSONFile(paths.Failures, &out) {
		return nil
	}

	if len(out.Categories) > 0 {
		reports := make([]model.FailureReport, 0, len(out.Categories))
		for _, category := range out.Categories {
			id := category.ID
			if id == "" {
				id = category.Label
			}
			categoryName := category.Label
			if categoryName == "" {
				categoryName = category.ID
			}
			summary := ""
			if category.Severity != "" {
				summary = "severity: " + category.Severity
			}
			reports = append(reports, model.FailureReport{
				ID:       id,
				Category: categoryName,
				Count:    category.Count,
				Summary:  summary,
			})
		}
		return reports
	}

	counts := make(map[string]int)
	for _, failure := range out.Failures {
		category := failure.Category
		if category == "" {
			category = "unknown"
		}
		counts[category]++
	}
	if len(counts) == 0 {
		return nil
	}

	categories := make([]string, 0, len(counts))
	for category := range counts {
		categories = append(categories, category)
	}
	sort.Slice(categories, func(i, j int) bool {
		if counts[categories[i]] == counts[categories[j]] {
			return categories[i] < categories[j]
		}
		return counts[categories[i]] > counts[categories[j]]
	})

	reports := make([]model.FailureReport, 0, len(categories))
	for _, category := range categories {
		reports = append(reports, model.FailureReport{
			ID:       category,
			Category: category,
			Count:    counts[category],
			Summary:  "mined from failure-miner.sh",
		})
	}
	return reports
}

// GetProposals reads data/proposals/proposals.json and converts pipeline
// impact/effort levels into the numeric scores the dashboard renders.
func GetProposals() []model.Proposal {
	paths := pipelinePaths()
	var out proposalEngineOutput
	if !readJSONFile(paths.Proposals, &out) {
		return nil
	}

	proposals := make([]model.Proposal, 0, len(out.Proposals))
	for _, proposal := range out.Proposals {
		status := proposal.Status
		if status == "" {
			status = "pending"
		}
		proposals = append(proposals, model.Proposal{
			ID:          proposal.ID,
			Title:       proposal.Title,
			ImpactScore: scoreLevel(proposal.Impact),
			EffortScore: scoreLevel(proposal.Effort),
			Status:      status,
		})
	}
	return proposals
}

// GetGates reads data/gates/gates.json and reports the validation-gate summary
// in the shape consumed by /layers/l6/gates.
func GetGates() []model.GateResult {
	paths := pipelinePaths()
	var out gateCheckOutput
	if !readJSONFile(paths.Gates, &out) {
		return nil
	}

	if len(out.Gates) == 0 {
		return proposalGateResults(out.ProposalResults)
	}

	gates := make([]model.GateResult, 0, len(out.Gates))
	for _, gate := range out.Gates {
		name := gate.Name
		if gate.ID != "" {
			if name != "" {
				name = gate.ID + ": " + name
			} else {
				name = gate.ID
			}
		}
		status := normalizeGateStatus(gate.Status)
		// gate-check.sh leaves zero-evaluation gates as PASS; report SKIP so an
		// empty run is not shown as a successful validation.
		if status == "PASS" && gate.TotalEvaluated == 0 && gate.PassCount == 0 && gate.FailCount == 0 {
			status = "SKIP"
		}
		errMsg := ""
		if gate.FailCount > 0 {
			errMsg = fmt.Sprintf("%d gate checks failed", gate.FailCount)
		} else if status == "FAIL" {
			errMsg = gate.Description
		}
		gates = append(gates, model.GateResult{
			Name:           name,
			Status:         status,
			PassCount:      gate.PassCount,
			FailCount:      gate.FailCount,
			TotalEvaluated: gate.TotalEvaluated,
			Error:          errMsg,
		})
	}
	return gates
}

func proposalGateResults(results []gateCheckProposal) []model.GateResult {
	gates := make([]model.GateResult, 0, len(results))
	for _, result := range results {
		name := result.Title
		if result.ProposalID != "" {
			if name != "" {
				name = result.ProposalID + ": " + name
			} else {
				name = result.ProposalID
			}
		}
		gates = append(gates, model.GateResult{
			Name:   name,
			Status: normalizeGateStatus(result.Overall),
		})
	}
	return gates
}

func normalizeGateStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pass", "passed", "ok", "success":
		return "PASS"
	case "fail", "failed", "error":
		return "FAIL"
	case "skip", "skipped":
		return "SKIP"
	default:
		return strings.ToUpper(status)
	}
}

// scoreLevel maps the proposal engine's low/medium/high/critical labels to
// the 1-4 scale rendered by the dashboard.
func scoreLevel(level string) int {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "critical":
		return 4
	case "high":
		return 3
	case "medium", "med":
		return 2
	case "low":
		return 1
	default:
		return 0
	}
}

func latestSnapshotTimestamp(snapshots []model.Snapshot) string {
	latest := ""
	for _, snapshot := range snapshots {
		if snapshot.Timestamp > latest {
			latest = snapshot.Timestamp
		}
	}
	return latest
}

// GetSnapshots reads data/snapshots/snapshot-log.json, falling back to a
// directory scan for snapshot dirs when the log has not been written yet.
func GetSnapshots() []model.Snapshot {
	snapshots := getSnapshotMetadata()
	for i := range snapshots {
		snapshots[i].Size = dirSize(snapshots[i].Path)
	}
	return snapshots
}

// getSnapshotMetadata returns snapshot identities and timestamps without
// walking every snapshot directory. Layer status only needs this metadata;
// the L7 snapshots endpoint fills in sizes through GetSnapshots.
func getSnapshotMetadata() []model.Snapshot {
	paths := pipelinePaths()
	var log snapshotLogOutput
	if readJSONFile(paths.SnapshotLog, &log) && len(log.Snapshots) > 0 {
		snapshots := make([]model.Snapshot, 0, len(log.Snapshots))
		for _, entry := range log.Snapshots {
			if entry.Name == "" || entry.Name != filepath.Base(entry.Name) {
				continue
			}
			path := filepath.Join(paths.SnapshotsDir, entry.Name)
			snapshots = append(snapshots, model.Snapshot{
				ID:        entry.Name,
				Timestamp: entry.Timestamp,
				Path:      path,
			})
		}
		return snapshots
	}

	entries, err := os.ReadDir(paths.SnapshotsDir)
	if err != nil {
		return nil
	}
	var snapshots []model.Snapshot
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(paths.SnapshotsDir, entry.Name())
		snapshots = append(snapshots, model.Snapshot{
			ID:        entry.Name(),
			Timestamp: info.ModTime().UTC().Format("2006-01-02T15:04:05Z"),
			Path:      path,
		})
	}
	return snapshots
}

func dirSize(path string) int64 {
	var size int64
	filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size
}
