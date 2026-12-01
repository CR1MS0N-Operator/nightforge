package collector

import (
	"sort"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// tokenTrackerOutput mirrors data/tokens/current.json written by
// scripts/harness/token-tracker.sh.
type tokenTrackerOutput struct {
	LastUpdated string `json:"last_updated"`
	PeriodDays  int    `json:"period_days"`
	Totals      struct {
		TotalTokensIn  int64   `json:"total_tokens_in"`
		TotalTokensOut int64   `json:"total_tokens_out"`
		TotalCostUSD   float64 `json:"total_cost_usd"`
		TotalSessions  int64   `json:"total_sessions"`
	} `json:"totals"`
	PerModel []tokenTrackerModel `json:"per_model"`
}

type tokenTrackerModel struct {
	Model      string  `json:"model"`
	TokensIn   int64   `json:"tokens_in"`
	TokensOut  int64   `json:"tokens_out"`
	CacheRead  int64   `json:"cache_read"`
	CacheWrite int64   `json:"cache_write"`
	Reasoning  int64   `json:"reasoning"`
	CostUSD    float64 `json:"cost_usd"`
	Requests   int64   `json:"requests"`
	Sessions   int64   `json:"sessions"`
	Provider   string  `json:"provider"`
}

// GetUsage reads the repo token-tracker pipeline output. Missing or empty
// output returns an empty slice rather than synthetic placeholder data.
func GetUsage() []model.UsageRecord {
	paths := pipelinePaths()
	var out tokenTrackerOutput
	if !readJSONFile(paths.Tokens, &out) {
		return nil
	}

	period := usagePeriod(out.PeriodDays)
	records := make([]model.UsageRecord, 0, len(out.PerModel))
	for _, entry := range out.PerModel {
		provider := strings.TrimSpace(entry.Provider)
		if provider == "" {
			provider = "unknown"
		}
		modelName := strings.TrimSpace(entry.Model)
		if modelName == "" {
			modelName = "unknown"
		}
		records = append(records, model.UsageRecord{
			Provider:     provider,
			Model:        modelName,
			TokensIn:     entry.TokensIn,
			TokensOut:    entry.TokensOut,
			Cost:         entry.CostUSD,
			Period:       period,
			Requests:     entry.Requests,
			Sessions:     entry.Sessions,
			RequestCount: entry.Sessions,
		})
	}

	sort.Slice(records, func(i, j int) bool {
		if records[i].Provider == records[j].Provider {
			return records[i].Model < records[j].Model
		}
		return records[i].Provider < records[j].Provider
	})
	return records
}

func usagePeriod(days int) string {
	switch {
	case days <= 1:
		return "day"
	case days <= 7:
		return "week"
	default:
		return "month"
	}
}
