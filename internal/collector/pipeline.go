package collector

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

// failureMinerOutput mirrors data/failures/failures.json.
type failureMinerOutput struct {
	Failures      []failureMinerFailure  `json:"failures"`
	Categories    []failureMinerCategory `json:"categories"`
	TotalFailures int                    `json:"total_failures"`
	LastUpdated   string                 `json:"last_updated"`
}

type failureMinerFailure struct {
	SessionID    string `json:"session_id"`
	Model        string `json:"model"`
	Provider     string `json:"provider"`
	ErrorCount   int    `json:"error_count"`
	StopReason   string `json:"stop_reason"`
	MessageCount int    `json:"message_count"`
	Category     string `json:"category"`
}

type failureMinerCategory struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Severity string `json:"severity"`
	Count    int    `json:"count"`
}

// proposalEngineOutput mirrors data/proposals/proposals.json.
type proposalEngineOutput struct {
	Proposals      []proposalEngineProposal `json:"proposals"`
	TotalProposals int                      `json:"total_proposals"`
	LastUpdated    string                   `json:"last_updated"`
}

type proposalEngineProposal struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Category      string `json:"category"`
	Impact        string `json:"impact"`
	Effort        string `json:"effort"`
	Status        string `json:"status"`
	FailureSource string `json:"failure_source"`
}

// gateCheckOutput mirrors data/gates/gates.json.
type gateCheckOutput struct {
	Gates           []gateCheckGate     `json:"gates"`
	ProposalResults []gateCheckProposal `json:"proposal_results"`
	TotalEvaluated  int                 `json:"total_proposals_evaluated"`
	LastUpdated     string              `json:"last_updated"`
}

type gateCheckGate struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	PassCount      int    `json:"pass_count"`
	FailCount      int    `json:"fail_count"`
	TotalEvaluated int    `json:"total_evaluated"`
}

type gateCheckProposal struct {
	ProposalID string `json:"proposal_id"`
	Title      string `json:"title"`
	Overall    string `json:"overall"`
}

// snapshotLogOutput mirrors data/snapshots/snapshot-log.json.
type snapshotLogOutput struct {
	Snapshots []snapshotLogEntry `json:"snapshots"`
	Rollbacks []snapshotLogEntry `json:"rollbacks"`
}

type snapshotLogEntry struct {
	Name      string `json:"name"`
	Timestamp string `json:"timestamp"`
	Label     string `json:"label"`
	Type      string `json:"type"`
	Snapshot  string `json:"snapshot"`
	Reason    string `json:"reason"`
}

const maxPipelineJSONBytes int64 = 16 * 1024 * 1024

// readFileBounded reads a pipeline artifact while bounding the memory and CPU
// one dashboard request can consume. Pipeline files are operator-owned data,
// not request input, but corrupt or hostile local state still must not turn a
// read-only GET into unbounded harnessd work.
func readFileBounded(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file: %s", path)
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("file exceeds %d byte pipeline limit: %s", maxBytes, path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file exceeds %d byte pipeline limit: %s", maxBytes, path)
	}
	return data, nil
}

// readJSONFile reads path into dst. It returns false for missing or invalid
// files so callers can fall back or report an empty pipeline state.
func readJSONFile(path string, dst any) bool {
	data, err := readFileBounded(path, maxPipelineJSONBytes)
	if err != nil {
		return false
	}
	return json.Unmarshal(data, dst) == nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// lastRunFromFile prefers the pipeline's own last_updated timestamp and falls
// back to the file modification time.
func lastRunFromFile(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}

	var meta struct {
		LastUpdated string `json:"last_updated"`
	}
	if data, err := readFileBounded(path, maxPipelineJSONBytes); err == nil && json.Unmarshal(data, &meta) == nil && meta.LastUpdated != "" {
		return meta.LastUpdated
	}
	return info.ModTime().UTC().Format(time.RFC3339)
}
