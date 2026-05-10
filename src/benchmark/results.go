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

// AgentStatistics holds per-invocation metrics reported by or derived from the agent.

// Result if a complete suite, including the toplevel summary and entire list of individual test results.
type SuiteResult struct {
	FeatureLevel  int                     `json:"feature_level"`
	SuiteId       string                  `json:"suite_id"`
	ExecutionTime string                  `json:"execution_time"`
	AgentInfo     SuiteAgentInfo          `json:"agent_info"`
	Benchmarks    []BenchmarkResultRecord `json:"tests"`
	Summary       SuiteResultSummary      `json:"summary"`
}

// A summary of a test suite execution.
type SuiteResultSummary struct {
	TotalBenchmarks          int                   `json:"total_tests"`
	TotalScore               int                   `json:"total_score"`
	AverageScore             float64               `json:"average_score"`
	ErrorCount               int                   `json:"errors"`
	AggregateAgentStatistics *ReportableAgentStats `json:"agent_statistics,omitempty"`
}

// Information about the agent used for entire suite.
type SuiteAgentInfo struct {
	Agent   string `json:"agent"`
	Version string `json:"version"`
	Model   string `json:"model,omitempty"`
}

// A record of individual test executed, whatever the type was.
type BenchmarkResultRecord struct {
	Label            string `json:"label"`
	Grade            int    `json:"grade"`
	GradeDescription string `json:"grade_description"`
	// One of the next two will be non-empty. If error is non-empty, it means the test failed to execute properly, and grade is likely 0. If error is empty, the test executed and grade is valid.
	IndividualAgentStatistics *ReportableAgentStats `json:"agent_statistics,omitempty"`
	Error                     string                `json:"error,omitempty"`
}

type ReportableAgentStats struct {
	AggregateDuration time.Duration `json:"duration_nanoseconds"`
	AggregateCost     float64       `json:"cost_usd"`
	AggregateTokens   int           `json:"token_count"`
}

// Make aggregate stats implement AgentStatistics interface by forwarding Duration and leaving the rest zero-valued.
func (a *ReportableAgentStats) Duration() time.Duration {
	return a.AggregateDuration
}
func (a *ReportableAgentStats) CostUsd() float64 {
	return a.AggregateCost
}
func (a *ReportableAgentStats) NumTokens() int {
	return a.AggregateTokens
}

func aggregateAgentStatistics(parts ...ai_agent.AgentStatistics) *ReportableAgentStats {
	agg := &ReportableAgentStats{
		AggregateDuration: 0,
		AggregateCost:     0,
		AggregateTokens:   0,
	}
	for _, p := range parts {
		if p == nil {
			continue
		}
		agg.AggregateDuration += p.Duration()
		agg.AggregateCost += p.CostUsd()
		agg.AggregateTokens += p.NumTokens()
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
				AggregateDuration: 0,
				AggregateCost:     0.0,
				AggregateTokens:   0,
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
		Error:                     err.Error(),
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
	filename := fmt.Sprintf("gavel_result_%s.json", t.Format("20060102_1504"))
	fullPath := filepath.Join(resultsDir, filename)

	buf, err := json.MarshalIndent(sr, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(fullPath, buf, 0644); err != nil {
		return "", fmt.Errorf("failed to write results file: %w", err)
	}

	return fullPath, nil
}
