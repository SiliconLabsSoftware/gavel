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
	SuiteId       string                  `json:"suite_id"`
	ExecutionTime string                  `json:"execution_time"`
	AgentInfo     SuiteAgentInfo          `json:"agent_info"`
	Benchmarks    []BenchmarkResultRecord `json:"tests"`
	Summary       SuiteResultSummary      `json:"summary"`
}

// A summary of a test suite execution.
type SuiteResultSummary struct {
	TotalTests               int                      `json:"total_tests"`
	AverageScore             float64                  `json:"average_score"`
	Errors                   int                      `json:"errors"`
	Duration                 time.Duration            `json:"duration_nanoseconds,omitempty"`
	AggregateAgentStatistics ai_agent.AgentStatistics `json:"agent_statistics,omitempty"`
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
	IndividualAgentStatistics ai_agent.AgentStatistics `json:"agent_statistics,omitempty"`
	Error                     string                   `json:"error,omitempty"`
}

func NewSuiteResult(suiteId string, startTime time.Time) *SuiteResult {
	return &SuiteResult{
		SuiteId:       suiteId,
		ExecutionTime: startTime.Format(time.RFC3339),
	}
}

func (sr *SuiteResult) RecordBenchmarkError(label string, err error) {
	grade, _ := GetGrade(0)
	sr.Benchmarks = append(sr.Benchmarks, BenchmarkResultRecord{
		Label:            label,
		Grade:            grade.Score,
		GradeDescription: grade.Description,
		Error:            err.Error(),
	})
}

func (sr *SuiteResult) RecordBenchmarkResult(label string, result AiBenchmarkResult) {
	var grade GavelGrade

	grade = result.Grade()
	sr.Benchmarks = append(sr.Benchmarks, BenchmarkResultRecord{
		Label:                     label,
		Grade:                     grade.Score,
		GradeDescription:          grade.Description,
		IndividualAgentStatistics: result.Statistics(),
	})
}

func (sr *SuiteResult) Finalize(totalDuration time.Duration, averageScore float64) {
	errorCount := 0
	for _, t := range sr.Benchmarks {
		if t.Error != "" {
			errorCount++
		}
	}
	sr.Summary = SuiteResultSummary{
		TotalTests:   len(sr.Benchmarks),
		AverageScore: averageScore,
		Errors:       errorCount,
		Duration:     totalDuration,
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
