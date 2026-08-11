/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"time"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
)

// GavelContextImplementation is the concrete implementation of GavelContext
type GavelContextImplementation struct {
	agent               ai_agent.InstalledAgent
	errors              []string
	sumScores           int
	numBenchmarks       int
	agentSessionReuse   bool
	benchmarksExecuted  int
	agentTimeout        time.Duration
	suiteAgentSharePath string
	suiteAgentShareSeq  int
}

// Each grade has a score of 1-10, and a description of what that score means.
type GavelGrade struct {
	Score       int
	Description string
}

// Raw JSON of a suite
type RawJsonSuite struct {
	Root              string
	Id                string                      `json:"id"`
	Description       string                      `json:"description"`
	ReuseSessionValue bool                        `json:"reuse_session"`
	QATests           []BenchmarkQAndA            `json:"q-and-a"`
	DirTest           []BenchmarkProjectDirectory `json:"project-directory"`
	AssertionTests    []RawAssertion              `json:"assertions"`
}

// Result if a complete suite, including the toplevel summary and entire list of individual test results.
type SuiteResult struct {
	FeatureLevel  int                     `json:"feature_level"`
	SuiteId       string                  `json:"suite_id"`
	ExecutionTime string                  `json:"execution_time"`
	AgentInfo     SuiteAgentInfo          `json:"agent_info"`
	Benchmarks    []BenchmarkResultRecord `json:"tests,omitempty"`
	Assertions    []AssertionResultRecord `json:"assertions,omitempty"`
	Summary       SuiteResultSummary      `json:"summary"`
}

// A summary of a test suite execution.
type SuiteResultSummary struct {
	TotalBenchmarks          int                    `json:"total_tests"`
	TotalScore               int                    `json:"total_score"`
	AverageScore             float64                `json:"average_score"`
	ErrorCount               int                    `json:"errors"`
	AggregateAgentStatistics *ReportableAgentStats  `json:"agent_statistics,omitempty"`
	AssertionSummary         AssertionResultSummary `json:"assertion_summary,omitempty"`
}

// AssertionResultSummary aggregates pass/fail counts for suite assertions.
type AssertionResultSummary struct {
	Total  int `json:"total"`
	Passed int `json:"passed"`
	Failed int `json:"failed"`
}

// AssertionResultRecord is one recorded pass/fail assertion outcome.
type AssertionResultRecord struct {
	Label   string `json:"label"`
	Type    string `json:"type"`
	Passed  bool   `json:"passed"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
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
	AggregateDuration         time.Duration `json:"duration_nanoseconds"`
	AggregateCost             float64       `json:"cost_usd"`
	AggregateInputTokens      int           `json:"input_token_count"`
	AggregateOutputTokens     int           `json:"output_token_count"`
	AggregateCacheReadTokens  int           `json:"cache_read_token_count"`
	AggregateCacheWriteTokens int           `json:"cache_write_token_count"`
}

func (rjs *RawJsonSuite) RootPath() string {
	return rjs.Root
}

func (rjs *RawJsonSuite) SuiteId() string {
	return rjs.Id
}

func (rjs *RawJsonSuite) SuiteDescription() string {
	return rjs.Description
}

func (rjs *RawJsonSuite) ReuseSession() bool {
	return rjs.ReuseSessionValue
}

func (rjs *RawJsonSuite) TestCount() int {
	return len(rjs.QATests) + len(rjs.DirTest)
}

func (rjs *RawJsonSuite) Benchmarks() []AiBenchmark {
	var tests []AiBenchmark
	for i := range rjs.QATests {
		tests = append(tests, &rjs.QATests[i])
	}
	for i := range rjs.DirTest {
		tests = append(tests, &rjs.DirTest[i])
	}
	return tests
}
