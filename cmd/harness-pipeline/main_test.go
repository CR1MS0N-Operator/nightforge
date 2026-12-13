package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestJSON(t *testing.T, path string, value any) {
	t.Helper()
	contents, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestJSON(t *testing.T, path string, target any) {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(contents, target); err != nil {
		t.Fatal(err)
	}
}

func TestParseSessionFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	lines := []string{
		`{"type":"session","id":"s1","timestamp":"2026-12-01T10:00:00Z"}`,
		`{"type":"title","title":"test session"}`,
		`{"type":"model_change","model":"openrouter/model-x"}`,
		`{"type":"message","message":{"role":"assistant","usage":{"input":10,"output":5,"totalTokens":15,"cost":{"total":0.001234567}},"content":[{"type":"toolCall"}],"stopReason":"toolUse"}}`,
		`{"type":"message","message":{"role":"toolResult","isError":true,"content":[]}}`,
		`{"type":"custom","customType":"session_exit","timestamp":"2026-12-01T10:05:00Z","data":{"reason":"done"}}`,
		`not-json`,
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	session := parseSessionFile(path)
	if session.SessionID != "s1" || session.SessionFile != "session.jsonl" {
		t.Fatalf("session identity = %+v", session)
	}
	if session.Title != "test session" || session.Provider != "openrouter" || session.Model != "model-x" {
		t.Fatalf("session metadata = %+v", session)
	}
	if session.TokensIn != 10 || session.TokensOut != 5 || session.TotalTokens != 15 {
		t.Fatalf("tokens = %+v", session)
	}
	if session.Cost != 0.001235 {
		t.Fatalf("cost = %v, want rounded 0.001235", session.Cost)
	}
	if session.MessageCount != 2 || session.ToolCalls != 1 || session.Errors != 1 {
		t.Fatalf("counts = %+v", session)
	}
	if session.EndedAt != "2026-12-01T10:05:00Z" || session.LastStopReason != "done" {
		t.Fatalf("ending = %+v", session)
	}
	if !sessionHasData(session) {
		t.Fatal("session should have data")
	}
}

func TestParseSessionsWritesOutputs(t *testing.T) {
	dir := t.TempDir()
	sessionDir := filepath.Join(dir, "sessions")
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		t.Fatal(err)
	}
	valid := `{"type":"session","id":"s1","timestamp":"2026-12-01T10:00:00Z"}` + "\n" +
		`{"type":"message","message":{"role":"assistant","usage":{"input":10,"output":5,"totalTokens":15,"cost":{"total":0.1}}}}` + "\n"
	if err := os.WriteFile(filepath.Join(sessionDir, "a.jsonl"), []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessionDir, "ignored.txt"), []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}

	sessionsPath := filepath.Join(dir, "pi-costs.json")
	dailyPath := filepath.Join(dir, "pi-costs-daily.json")
	var stdout bytes.Buffer
	if err := parseSessions(sessionDir, sessionsPath, dailyPath, "2026-12-13T00:00:00Z", &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "Parsed 1 sessions, 1 days\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	var sessions piSessionsOutput
	readTestJSON(t, sessionsPath, &sessions)
	if len(sessions.Sessions) != 1 || sessions.Sessions[0].SessionID != "s1" {
		t.Fatalf("sessions = %+v", sessions)
	}
	var daily piDailyOutput
	readTestJSON(t, dailyPath, &daily)
	if len(daily.Daily) != 1 || daily.Daily[0].Date != "2026-12-01" || daily.Daily[0].TokensIn != 10 || daily.Daily[0].Cost != 0.1 {
		t.Fatalf("daily = %+v", daily)
	}
}

func TestParseSessionsHandlesMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	sessionsPath := filepath.Join(dir, "pi-costs.json")
	dailyPath := filepath.Join(dir, "pi-costs-daily.json")
	var stdout bytes.Buffer
	if err := parseSessions(filepath.Join(dir, "missing"), sessionsPath, dailyPath, "now", &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "No Pi session data found\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
	var sessions piSessionsOutput
	readTestJSON(t, sessionsPath, &sessions)
	if len(sessions.Sessions) != 0 {
		t.Fatalf("sessions = %+v", sessions)
	}
}

func TestMineFailuresMatchesCategories(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "pi-costs.json")
	writeTestJSON(t, inputPath, map[string]any{"sessions": []map[string]any{
		{"session_id": "stop", "errors": 1, "last_stop_reason": "error", "message_count": 2, "model": "m", "provider": "p"},
		{"session_id": "tool", "errors": 6, "last_stop_reason": "", "message_count": 3, "model": "m", "provider": "p"},
		{"session_id": "timeout", "errors": 1, "last_stop_reason": "timeout", "message_count": 4, "model": "m", "provider": "p"},
		{"session_id": "unknown", "errors": 0, "last_stop_reason": "error", "message_count": 5, "model": "m", "provider": "p"},
		{"session_id": "clean", "errors": 0, "last_stop_reason": "", "message_count": 1, "model": "m", "provider": "p"},
	}})

	var stdout bytes.Buffer
	if err := mineFailures(inputPath, dir, "now", &stdout); err != nil {
		t.Fatal(err)
	}
	var output failuresOutput
	readTestJSON(t, filepath.Join(dir, "failures.json"), &output)
	if output.TotalFailures != 4 {
		t.Fatalf("total = %d, want 4", output.TotalFailures)
	}
	wantCategories := map[string]int{"stop_reason_error": 1, "tool_error": 1, "timeout": 1, "unknown": 1}
	if len(output.Categories) != len(wantCategories) {
		t.Fatalf("categories = %+v", output.Categories)
	}
	for _, category := range output.Categories {
		if wantCategories[category.ID] != category.Count {
			t.Fatalf("category %s count = %d", category.ID, category.Count)
		}
	}
	if stdout.String() != "Mined 4 failures across 4 categories\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestWriteProposalsThresholds(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "failures.json")
	writeTestJSON(t, inputPath, map[string]any{
		"total_failures": 51,
		"categories": []map[string]any{
			{"id": "tool_error", "count": 6},
			{"id": "api_error", "count": 1},
			{"id": "timeout", "count": 1},
			{"id": "stop_reason_error", "count": 4},
		},
	})

	var stdout bytes.Buffer
	if err := writeProposals(inputPath, dir, "now", &stdout); err != nil {
		t.Fatal(err)
	}
	var output proposalsOutput
	readTestJSON(t, filepath.Join(dir, "proposals.json"), &output)
	if output.TotalProposals != 5 {
		t.Fatalf("proposals = %+v", output)
	}
	if output.Proposals[0].Description != "Tool execution errors account for 6 failures. Consider adding retry logic, timeout handling, and better error reporting." {
		t.Fatalf("description = %q", output.Proposals[0].Description)
	}
	if stdout.String() != "Generated 5 proposals from 51 failures\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestCheckGatesEvaluatesRules(t *testing.T) {
	dir := t.TempDir()
	proposalsPath := filepath.Join(dir, "proposals.json")
	failuresPath := filepath.Join(dir, "failures.json")
	writeTestJSON(t, proposalsPath, map[string]any{"proposals": []map[string]any{
		{"id": "pass", "title": "passing", "effort": "low", "impact": "medium", "failure_source": "tool_error", "description": "this is long enough to be actionable"},
		{"id": "fail", "title": "failing", "effort": "high", "impact": "medium", "failure_source": "", "description": "short"},
	}})
	writeTestJSON(t, failuresPath, map[string]any{"total_failures": 2})

	var stdout bytes.Buffer
	if err := checkGates(proposalsPath, failuresPath, dir, "now", &stdout); err != nil {
		t.Fatal(err)
	}
	var output gatesOutput
	readTestJSON(t, filepath.Join(dir, "gates.json"), &output)
	if output.TotalProposalsEvaluated != 2 {
		t.Fatalf("output = %+v", output)
	}
	if output.ProposalResults[0].Overall != "pass" || output.ProposalResults[1].Overall != "fail" {
		t.Fatalf("results = %+v", output.ProposalResults)
	}
	if output.ProposalResults[1].Gates["G2"] != "fail" || output.ProposalResults[1].Gates["G4"] != "fail" || output.ProposalResults[1].Gates["G5"] != "fail" {
		t.Fatalf("failed gates = %+v", output.ProposalResults[1].Gates)
	}
	if output.Gates[1].FailCount != 1 || output.Gates[3].FailCount != 1 || output.Gates[4].FailCount != 1 {
		t.Fatalf("gate counts = %+v", output.Gates)
	}
}

func TestSnapshotAndRollbackLog(t *testing.T) {
	dir := t.TempDir()
	var stdout bytes.Buffer
	if err := appendSnapshot("2026-12-13T01:02:03Z", "baseline", "snap-1", dir, &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "Snapshot snap-1 recorded\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	logPath := filepath.Join(dir, "snapshot-log.json")
	stdout.Reset()
	if err := listSnapshots(logPath, &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "  snap-1  (baseline)  2026-12-13T01:02:03\n" {
		t.Fatalf("list = %q", stdout.String())
	}

	stdout.Reset()
	if err := appendRollback("snap-1", "test", "2026-12-13T01:03:03Z", logPath, &stdout); err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "Rollback to snap-1 recorded\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}

	var log map[string]any
	readTestJSON(t, logPath, &log)
	if len(objectSlice(log, "snapshots")) != 1 || len(objectSlice(log, "rollbacks")) != 1 {
		t.Fatalf("log = %+v", log)
	}
}
