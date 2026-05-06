/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// A record of individual test executed, whatever the type was.
type TestResultRecord struct {
	Label            string          `json:"label"`
	Grade            int             `json:"grade"`
	GradeDescription string          `json:"grade_description"`
	AgentStatistics  AgentStatistics `json:"agent_statistics,omitempty"`
	Error            string          `json:"error,omitempty"`
}

// A summary of a test suite execution.
type SuiteResultSummary struct {
	TotalTests      int             `json:"total_tests"`
	AverageScore    float64         `json:"average_score"`
	Errors          int             `json:"errors"`
	Duration        time.Duration   `json:"duration_nanoseconds,omitempty"`
	AgentStatistics AgentStatistics `json:"agent_statistics,omitempty"`
}

type SuiteAgentInfo struct {
	Agent   string `json:"agent"`
	Version string `json:"version"`
	Model   string `json:"model,omitempty"`
}

// Result if a complete suite, including the toplevel summary and entire list of individual test results.
type SuiteResult struct {
	SuiteId       string             `json:"suite_id"`
	ExecutionTime string             `json:"execution_time"`
	AgentInfo     SuiteAgentInfo     `json:"agent_info"`
	Tests         []TestResultRecord `json:"tests"`
	Summary       SuiteResultSummary `json:"summary"`
}

func NewSuiteResult(suiteId string, startTime time.Time) *SuiteResult {
	return &SuiteResult{
		SuiteId:       suiteId,
		ExecutionTime: startTime.Format(time.RFC3339),
	}
}

func (sr *SuiteResult) RecordTestResult(label string, result AiTestResult) {
	sr.Tests = append(sr.Tests, TestResultRecord{
		Label:            label,
		Grade:            result.Grade().Score,
		GradeDescription: result.Grade().Description,
		AgentStatistics:  result.Statistics(),
	})
}

func (sr *SuiteResult) RecordTestError(label string, err error, result AiTestResult) {
	sr.Tests = append(sr.Tests, TestResultRecord{
		Label:           label,
		Grade:           0,
		AgentStatistics: result.Statistics(),
		Error:           err.Error(),
	})
}

// mergeTestWallClock merges base with wall-clock duration d. If base is nil, returns a stats value with only Duration set.
func mergeTestWallClock(base *AgentStatistics, d time.Duration) *AgentStatistics {
	if base == nil {
		return &AgentStatistics{Duration: d}
	}
	merged := *base
	merged.Duration = d
	return &merged
}

func (sr *SuiteResult) Finalize(totalDuration time.Duration, averageScore float64) {
	errorCount := 0
	for _, t := range sr.Tests {
		if t.Error != "" {
			errorCount++
		}
	}
	sr.Summary = SuiteResultSummary{
		TotalTests:   len(sr.Tests),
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

// AgentStatistics holds per-invocation metrics reported by or derived from the agent.
type AgentStatistics struct {
	TokenCount int           `json:"token_count"`
	Duration   time.Duration `json:"duration_nanoseconds,omitempty"`
}
