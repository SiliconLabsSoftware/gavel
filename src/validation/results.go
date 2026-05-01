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

type TestResultRecord struct {
	Label            string  `json:"label"`
	Grade            int     `json:"grade"`
	GradeDescription string  `json:"grade_description"`
	DurationSeconds  float64 `json:"duration_seconds"`
	Error            string  `json:"error,omitempty"`
}

type SuiteResultSummary struct {
	TotalTests           int     `json:"total_tests"`
	AverageScore         float64 `json:"average_score"`
	Errors               int     `json:"errors"`
	TotalDurationSeconds float64 `json:"total_duration_seconds"`
}

type SuiteAgentInfo struct {
	Agent   string `json:"agent"`
	Version string `json:"version"`
	Model   string `json:"model,omitempty"`
}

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

func (sr *SuiteResult) RecordTestResult(label string, grade GavelGrade, duration time.Duration) {
	sr.Tests = append(sr.Tests, TestResultRecord{
		Label:            label,
		Grade:            grade.Score,
		GradeDescription: grade.Description,
		DurationSeconds:  duration.Seconds(),
	})
}

func (sr *SuiteResult) RecordTestError(label string, err error, duration time.Duration) {
	sr.Tests = append(sr.Tests, TestResultRecord{
		Label:           label,
		Grade:           0,
		DurationSeconds: duration.Seconds(),
		Error:           err.Error(),
	})
}

func (sr *SuiteResult) Finalize(totalDuration time.Duration, averageScore float64) {
	errorCount := 0
	for _, t := range sr.Tests {
		if t.Error != "" {
			errorCount++
		}
	}
	sr.Summary = SuiteResultSummary{
		TotalTests:           len(sr.Tests),
		AverageScore:         averageScore,
		Errors:               errorCount,
		TotalDurationSeconds: totalDuration.Seconds(),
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
