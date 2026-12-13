package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type piSession struct {
	SessionFile    string  `json:"session_file"`
	SessionID      any     `json:"session_id"`
	StartedAt      any     `json:"started_at"`
	EndedAt        any     `json:"ended_at"`
	Title          any     `json:"title"`
	Model          any     `json:"model"`
	Provider       any     `json:"provider"`
	API            any     `json:"api"`
	TokensIn       int     `json:"tokens_in"`
	TokensOut      int     `json:"tokens_out"`
	TotalTokens    int     `json:"total_tokens"`
	Cost           float64 `json:"cost"`
	MessageCount   int     `json:"message_count"`
	ToolCalls      int     `json:"tool_calls"`
	LastStopReason any     `json:"last_stop_reason"`
	Errors         int     `json:"errors"`
}

type piSessionsOutput struct {
	Sessions    []piSession `json:"sessions"`
	LastUpdated string      `json:"last_updated"`
}

type piDailyOutput struct {
	Daily       []piDailyCost `json:"daily"`
	LastUpdated string        `json:"last_updated"`
}

type piDailyCost struct {
	Date      string  `json:"date"`
	TokensIn  int     `json:"tokens_in"`
	TokensOut int     `json:"tokens_out"`
	Cost      float64 `json:"cost"`
	Sessions  int     `json:"sessions"`
}

func forEachLine(reader io.Reader, handle func([]byte)) error {
	buffered := bufio.NewReaderSize(reader, 64*1024)
	for {
		line, err := buffered.ReadBytes('\n')
		line = bytes.TrimSpace(line)
		if len(line) != 0 {
			handle(line)
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func parseSessionFile(path string) piSession {
	session := piSession{SessionFile: filepath.Base(path)}

	file, err := os.Open(path)
	if err != nil {
		return session
	}
	defer file.Close()

	_ = forEachLine(file, func(line []byte) {
		var event map[string]any
		if json.Unmarshal(line, &event) != nil {
			return
		}

		switch stringValue(event["type"]) {
		case "session":
			session.SessionID = event["id"]
			session.StartedAt = event["timestamp"]

		case "title":
			session.Title = event["title"]

		case "model_change":
			model := stringValue(event["model"])
			if model != "" && emptyValue(session.Model) {
				if before, after, found := strings.Cut(model, "/"); found {
					session.Provider = before
					session.Model = after
				} else {
					session.Model = model
				}
			}

		case "message":
			message := mapValue(event["message"])
			if message == nil {
				message = make(map[string]any)
			}
			role := stringValue(message["role"])
			session.MessageCount++

			if role == "assistant" {
				provider := firstNonEmptyString(event["provider"], message["provider"])
				model := firstNonEmptyString(event["model"], message["model"])
				api := firstNonEmptyString(event["api"], message["api"])

				if provider != "" && emptyValue(session.Provider) {
					session.Provider = provider
				}
				if model != "" && emptyValue(session.Model) {
					session.Model = model
				}
				if api != "" && emptyValue(session.API) {
					session.API = api
				}

				usage := mapValue(message["usage"])
				if len(usage) == 0 {
					usage = mapValue(event["usage"])
				}
				if len(usage) != 0 {
					session.TokensIn += intValue(usage["input"])
					session.TokensOut += intValue(usage["output"])
					session.TotalTokens += intValue(usage["totalTokens"])

					costTotal := 0.0
					if cost := mapValue(usage["cost"]); cost != nil {
						costTotal = floatValue(cost["total"])
					}
					if costTotal < 0 || costTotal > 100.0 {
						costTotal = 0
					}
					session.Cost += costTotal
				}

				stop := firstNonEmptyString(message["stopReason"], event["stopReason"])
				if stop != "" {
					session.LastStopReason = stop
				}
			}

			if content, ok := message["content"].([]any); ok {
				for _, item := range content {
					if object := mapValue(item); object != nil && object["type"] == "toolCall" {
						session.ToolCalls++
					}
				}
			}

			if role == "toolResult" && truthy(message["isError"]) {
				session.Errors++
			}

		case "custom":
			if event["customType"] == "session_exit" {
				session.EndedAt = event["timestamp"]
				if data := mapValue(event["data"]); data != nil {
					if reason := stringValue(data["reason"]); reason != "" {
						session.LastStopReason = reason
					}
				}
			}
		}
	})

	session.Cost = round6(session.Cost)
	return session
}

func sessionHasData(session piSession) bool {
	return truthy(session.SessionID) || session.TotalTokens > 0
}

func collectSessionFiles(sessionDir string) []string {
	files := make([]string, 0)
	_ = filepath.WalkDir(sessionDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".jsonl") {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files
}

func writeEmptySessionOutputs(sessionsPath, dailyPath, now string, stdout io.Writer) error {
	if err := writeJSONFile(sessionsPath, piSessionsOutput{Sessions: []piSession{}, LastUpdated: now}); err != nil {
		return err
	}
	if err := writeJSONFile(dailyPath, piDailyOutput{Daily: []piDailyCost{}, LastUpdated: now}); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "No Pi session data found")
	return nil
}

func parseSessions(sessionDir, sessionsPath, dailyPath, now string, stdout io.Writer) error {
	sessions := make([]piSession, 0)
	for _, path := range collectSessionFiles(sessionDir) {
		session := parseSessionFile(path)
		if sessionHasData(session) {
			sessions = append(sessions, session)
		}
	}

	if len(sessions) == 0 {
		return writeEmptySessionOutputs(sessionsPath, dailyPath, now, stdout)
	}

	if err := writeJSONFile(sessionsPath, piSessionsOutput{Sessions: sessions, LastUpdated: now}); err != nil {
		return err
	}

	dailyByDate := make(map[string]*piDailyCost)
	for _, session := range sessions {
		started := stringValue(session.StartedAt)
		if started == "" {
			continue
		}
		date := started
		if len(date) > 10 {
			date = date[:10]
		}
		day := dailyByDate[date]
		if day == nil {
			day = &piDailyCost{Date: date}
			dailyByDate[date] = day
		}
		day.TokensIn += session.TokensIn
		day.TokensOut += session.TokensOut
		day.Cost += session.Cost
		day.Sessions++
	}

	daily := make([]piDailyCost, 0, len(dailyByDate))
	for _, day := range dailyByDate {
		day.Cost = round6(day.Cost)
		daily = append(daily, *day)
	}
	sort.Slice(daily, func(i, j int) bool { return daily[i].Date > daily[j].Date })

	if err := writeJSONFile(dailyPath, piDailyOutput{Daily: daily, LastUpdated: now}); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Parsed %d sessions, %d days\n", len(sessions), len(daily))
	return nil
}
