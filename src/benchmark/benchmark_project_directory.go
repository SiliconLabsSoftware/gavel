/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"
	"path/filepath"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// A test represing a coding task. A pointer to this struct is an AiBenchmark interface.

type ProjectDirectoryTestExpectations struct {
	File    string `json:"file"`
	Changes string `json:"changes"`
}

// Implements AiBenchmark interface.
type ProjectDirectoryTest struct {
	TestLabel      string                             `json:"label"`
	Directory      string                             `json:"directory"`
	TestPrompt     string                             `json:"question"`
	ExpectedResult []ProjectDirectoryTestExpectations `json:"expected"`
}

// Implements AiBenchmarkResult interface.
type ProjectDirectoryTestResult struct {
	ObtainedGrade   GavelGrade
	AgentStatistics ai_agent.AgentStatistics `json:"agentStatistics,omitempty"`
}

func (r *ProjectDirectoryTestResult) Grade() GavelGrade {
	return r.ObtainedGrade
}

func (r *ProjectDirectoryTestResult) Statistics() ai_agent.AgentStatistics {
	return r.AgentStatistics
}

func (t *ProjectDirectoryTest) Prompt() string {
	return t.TestPrompt
}

func (t *ProjectDirectoryTest) ExpectedAnswer() string {
	return ""
}

func (t *ProjectDirectoryTest) Label() string {
	return t.TestLabel
}

func (t *ProjectDirectoryTest) ExecuteBenchmark(ctx GavelContext, rootDir string, f *w_go.FeedbackStyle) (AiBenchmarkResult, error) {
	actualPrompt := fmt.Sprintf("Please look into your current directory and perform the following task:\n%s\nAfter you are done, please add a final line with a string 'SUCCESS', if the task was successful.", t.TestPrompt)
	response, err := ctx.Prompt(actualPrompt, promptOptsForAgentStep(filepath.Join(rootDir, t.Directory), ctx, f))
	if err != nil {
		return nil, err
	}

	// Ok, it claims it did something useful.
	return &ProjectDirectoryTestResult{
		ObtainedGrade: GavelGrade{
			Score:       10,
			Description: "Assumed success if no error was returned.",
		},
		AgentStatistics: response.Statistics(),
	}, nil
}
