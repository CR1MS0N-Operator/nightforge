// token-rollup merges per-profile token tracker JSON rollups into the
// data/tokens/current.json shape consumed by TETHER.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type perModelInput struct {
	Model      string  `json:"model"`
	Provider   string  `json:"provider"`
	TokensIn   int64   `json:"tokens_in"`
	TokensOut  int64   `json:"tokens_out"`
	CacheRead  int64   `json:"cache_read"`
	CacheWrite int64   `json:"cache_write"`
	Reasoning  int64   `json:"reasoning"`
	CostUSD    float64 `json:"cost_usd"`
	Requests   int64   `json:"requests"`
	Sessions   int64   `json:"sessions"`
}

type dailyInput struct {
	Date      string  `json:"date"`
	TokensIn  int64   `json:"tokens_in"`
	TokensOut int64   `json:"tokens_out"`
	CostUSD   float64 `json:"cost_usd"`
	Sessions  int64   `json:"sessions"`
}

type totalsInput struct {
	TotalTokensIn  int64   `json:"total_tokens_in"`
	TotalTokensOut int64   `json:"total_tokens_out"`
	TotalCostUSD   float64 `json:"total_cost_usd"`
	TotalSessions  int64   `json:"total_sessions"`
}

type totalsOutput struct {
	TotalTokensIn  int64   `json:"total_tokens_in"`
	TotalTokensOut int64   `json:"total_tokens_out"`
	TotalCostUSD   float64 `json:"total_cost_usd"`
	TotalSessions  int64   `json:"total_sessions"`
}

type perModelOutput struct {
	Model      string  `json:"model"`
	Provider   *string `json:"provider"`
	TokensIn   int64   `json:"tokens_in"`
	TokensOut  int64   `json:"tokens_out"`
	CacheRead  int64   `json:"cache_read"`
	CacheWrite int64   `json:"cache_write"`
	Reasoning  int64   `json:"reasoning"`
	CostUSD    float64 `json:"cost_usd"`
	Requests   int64   `json:"requests"`
	Sessions   int64   `json:"sessions"`
}

type dailyOutput struct {
	Date      string  `json:"date"`
	TokensIn  int64   `json:"tokens_in"`
	TokensOut int64   `json:"tokens_out"`
	CostUSD   float64 `json:"cost_usd"`
	Sessions  int64   `json:"sessions"`
}

type output struct {
	LastUpdated string           `json:"last_updated"`
	PeriodDays  int              `json:"period_days"`
	Totals      totalsOutput     `json:"totals"`
	PerModel    []perModelOutput `json:"per_model"`
	Daily       []dailyOutput    `json:"daily"`
}

type modelKey struct {
	model    string
	provider string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("token-rollup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tmpDir := fs.String("tmpdir", "", "directory containing pm.*.json, dy.*.json, and tt.*.json rollups")
	outPath := fs.String("out", "", "output JSON path")
	lastUpdated := fs.String("last-updated", "", "last_updated timestamp")
	periodDays := fs.Int("period-days", 30, "rollup period in days")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *tmpDir == "" || *outPath == "" {
		fmt.Fprintln(stderr, "token-rollup: -tmpdir and -out are required")
		return 2
	}

	merged, err := merge(*tmpDir, *lastUpdated, *periodDays)
	if err != nil {
		fmt.Fprintln(stderr, "token-rollup:", err)
		return 1
	}
	data, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, "token-rollup:", err)
		return 1
	}
	data = append(data, '\n')
	if err := writePrivateAtomic(*outPath, data); err != nil {
		fmt.Fprintln(stderr, "token-rollup:", err)
		return 1
	}
	fmt.Fprintf(stdout, "Written %d models, %d days to %s\n", len(merged.PerModel), len(merged.Daily), *outPath)
	return 0
}

func writePrivateAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".token-rollup-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func merge(tmpDir, lastUpdated string, periodDays int) (output, error) {
	perModel, err := readJSONFiles[perModelInput](tmpDir, "pm.")
	if err != nil {
		return output{}, err
	}
	daily, err := readJSONFiles[dailyInput](tmpDir, "dy.")
	if err != nil {
		return output{}, err
	}
	totals, err := readJSONFiles[totalsInput](tmpDir, "tt.")
	if err != nil {
		return output{}, err
	}

	models := mergePerModel(perModel)
	days := mergeDaily(daily)
	total := mergeTotals(totals)

	return output{
		LastUpdated: lastUpdated,
		PeriodDays:  periodDays,
		Totals:      total,
		PerModel:    models,
		Daily:       days,
	}, nil
}

func readJSONFiles[T any](dir, prefix string) ([]T, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, ".json") {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	sort.Strings(paths)
	rows := make([]T, 0)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		if len(strings.TrimSpace(string(data))) == 0 {
			continue
		}
		var fileRows []T
		if err := json.Unmarshal(data, &fileRows); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		rows = append(rows, fileRows...)
	}
	return rows, nil
}

func mergePerModel(rows []perModelInput) []perModelOutput {
	type aggregate struct {
		perModelOutput
		provider string
	}
	merged := make(map[modelKey]*aggregate)
	for _, row := range rows {
		modelName := strings.TrimSpace(row.Model)
		if modelName == "" {
			continue
		}
		provider := strings.TrimSpace(row.Provider)
		key := modelKey{model: modelName, provider: provider}
		current := merged[key]
		if current == nil {
			current = &aggregate{provider: provider}
			current.Model = modelName
			merged[key] = current
		}
		current.TokensIn += row.TokensIn
		current.TokensOut += row.TokensOut
		current.CacheRead += row.CacheRead
		current.CacheWrite += row.CacheWrite
		current.Reasoning += row.Reasoning
		current.CostUSD += row.CostUSD
		current.Requests += row.Requests
		current.Sessions += row.Sessions
	}

	out := make([]perModelOutput, 0, len(merged))
	for _, item := range merged {
		item.CostUSD = roundCost(item.CostUSD)
		if item.provider != "" {
			provider := item.provider
			item.Provider = &provider
		}
		out = append(out, item.perModelOutput)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TokensIn != out[j].TokensIn {
			return out[i].TokensIn > out[j].TokensIn
		}
		if out[i].Model != out[j].Model {
			return out[i].Model < out[j].Model
		}
		return providerString(out[i].Provider) < providerString(out[j].Provider)
	})
	return out
}

func mergeDaily(rows []dailyInput) []dailyOutput {
	merged := make(map[string]*dailyOutput)
	for _, row := range rows {
		date := strings.TrimSpace(row.Date)
		if date == "" {
			continue
		}
		current := merged[date]
		if current == nil {
			current = &dailyOutput{Date: date}
			merged[date] = current
		}
		current.TokensIn += row.TokensIn
		current.TokensOut += row.TokensOut
		current.CostUSD += row.CostUSD
		current.Sessions += row.Sessions
	}

	dates := make([]string, 0, len(merged))
	for date := range merged {
		dates = append(dates, date)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dates)))
	out := make([]dailyOutput, 0, len(dates))
	for _, date := range dates {
		row := *merged[date]
		row.CostUSD = roundCost(row.CostUSD)
		out = append(out, row)
	}
	return out
}

func mergeTotals(rows []totalsInput) totalsOutput {
	var total totalsOutput
	var cost float64
	for _, row := range rows {
		total.TotalTokensIn += row.TotalTokensIn
		total.TotalTokensOut += row.TotalTokensOut
		cost += row.TotalCostUSD
		total.TotalSessions += row.TotalSessions
	}
	total.TotalCostUSD = roundCost(cost)
	return total
}

func providerString(provider *string) string {
	if provider == nil {
		return ""
	}
	return *provider
}

func roundCost(value float64) float64 {
	return math.Round(value*1_000_000_000) / 1_000_000_000
}
