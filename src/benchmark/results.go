/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
)

// Make aggregate stats implement AgentStatistics interface by forwarding Duration and leaving the rest zero-valued.
func (a *ReportableAgentStats) Duration() time.Duration {
	return a.AggregateDuration
}
func (a *ReportableAgentStats) CostUsd() float64 {
	return a.AggregateCost
}
func (a *ReportableAgentStats) InputTokens() int {
	return a.AggregateInputTokens
}
func (a *ReportableAgentStats) OutputTokens() int {
	return a.AggregateOutputTokens
}
func (a *ReportableAgentStats) CacheReadTokens() int {
	return a.AggregateCacheReadTokens
}
func (a *ReportableAgentStats) CacheWriteTokens() int {
	return a.AggregateCacheWriteTokens
}

func aggregateAgentStatistics(parts ...ai_agent.AgentStatistics) *ReportableAgentStats {
	agg := &ReportableAgentStats{
		AggregateDuration:         0,
		AggregateCost:             0,
		AggregateInputTokens:      0,
		AggregateOutputTokens:     0,
		AggregateCacheReadTokens:  0,
		AggregateCacheWriteTokens: 0,
	}
	for _, p := range parts {
		if p == nil {
			continue
		}
		agg.AggregateDuration += p.Duration()
		agg.AggregateCost += p.CostUsd()
		agg.AggregateInputTokens += p.InputTokens()
		agg.AggregateOutputTokens += p.OutputTokens()
		agg.AggregateCacheReadTokens += p.CacheReadTokens()
		agg.AggregateCacheWriteTokens += p.CacheWriteTokens()
	}
	return agg
}

func NewSuiteResult(suiteId string, startTime time.Time, agentInfo SuiteAgentInfo) *SuiteResult {
	return &SuiteResult{
		SuiteId:       suiteId,
		ExecutionTime: startTime.Format(time.RFC3339),
		AgentInfo:     agentInfo,
		Summary: SuiteResultSummary{
			TotalBenchmarks: 0,
			TotalScore:      0,
			AverageScore:    0,
			ErrorCount:      0,
			AggregateAgentStatistics: &ReportableAgentStats{
				AggregateDuration:         0,
				AggregateCost:             0.0,
				AggregateInputTokens:      0,
				AggregateOutputTokens:     0,
				AggregateCacheReadTokens:  0,
				AggregateCacheWriteTokens: 0,
			},
		},
	}
}

func (sr *SuiteResult) RecordBenchmarkError(label string, err error) {
	grade, _ := GetGrade(0)
	sr.Benchmarks = append(sr.Benchmarks, BenchmarkResultRecord{
		Label:                     label,
		Grade:                     grade.Score,
		GradeDescription:          grade.Description,
		Error:                     formatError(err),
		IndividualAgentStatistics: nil,
	})
	sr.Summary.ErrorCount++
	sr.Summary.TotalBenchmarks++
}

func (sr *SuiteResult) RecordBenchmarkResult(label string, result AiBenchmarkResult) {
	var grade GavelGrade

	grade = result.Grade()
	sr.Benchmarks = append(sr.Benchmarks, BenchmarkResultRecord{
		Label:                     label,
		Grade:                     grade.Score,
		GradeDescription:          grade.Description,
		IndividualAgentStatistics: aggregateAgentStatistics(result.Statistics()),
	})
	sr.Summary.TotalBenchmarks++
	sr.Summary.TotalScore += grade.Score
	sr.Summary.AggregateAgentStatistics = aggregateAgentStatistics(sr.Summary.AggregateAgentStatistics, result.Statistics())
}

func (sr *SuiteResult) RecordAssertionResult(assertion Assertion, result AssertionResult) {
	rec := AssertionResultRecord{
		Label:   assertion.Label(),
		Type:    assertion.Type(),
		Passed:  result.Passed(),
		Message: result.Message(),
	}
	if err := result.ExecutionError(); err != nil {
		rec.Error = formatError(err)
	}
	sr.Assertions = append(sr.Assertions, rec)
	sr.Summary.AssertionSummary.Total++
	if result.Passed() {
		sr.Summary.AssertionSummary.Passed++
	} else {
		sr.Summary.AssertionSummary.Failed++
	}
}

func (sr *SuiteResult) Finalize(totalDuration time.Duration, averageScore float64) {
	if sr.Summary.TotalBenchmarks > 0 {
		sr.Summary.AverageScore = float64(sr.Summary.TotalScore) / float64(sr.Summary.TotalBenchmarks)
	} else {
		sr.Summary.AverageScore = 0.0
	}
}

func (sr *SuiteResult) WriteToFile(baseDir string) (string, error) {
	resultsDir := filepath.Join(baseDir, "result")
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create results directory: %w", err)
	}

	t, _ := time.Parse(time.RFC3339, sr.ExecutionTime)
	base := fmt.Sprintf("gavel_result_%s", t.Format("20060102_1504"))
	fullPath := filepath.Join(resultsDir, base+".json")
	for i := 2; ; i++ {
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			break
		}
		fullPath = filepath.Join(resultsDir, fmt.Sprintf("%s-%d.json", base, i))
	}

	buf, err := json.MarshalIndent(sr, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(fullPath, buf, 0644); err != nil {
		return "", fmt.Errorf("failed to write results file: %w", err)
	}

	return fullPath, nil
}
