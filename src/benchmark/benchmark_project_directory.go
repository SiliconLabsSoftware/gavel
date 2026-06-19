/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// A test represing a coding task. A pointer to this struct is an AiBenchmark interface.
type BenchmarkProjectDirectoryExpectations struct {
	File    string `json:"file"`
	Changes string `json:"changes"`
}

// Implements AiBenchmark interface.
type BenchmarkProjectDirectory struct {
	TestLabel      string                                  `json:"label"`
	Directory      string                                  `json:"directory"`
	TestPrompt     string                                  `json:"question"`
	ExpectedResult []BenchmarkProjectDirectoryExpectations `json:"expected"`
}

// Implements AiBenchmarkResult interface.
type BenchmarkProjectDirectoryResult struct {
	ObtainedGrade   GavelGrade
	AgentStatistics ai_agent.AgentStatistics `json:"agentStatistics,omitempty"`
}

func (r *BenchmarkProjectDirectoryResult) Grade() GavelGrade {
	return r.ObtainedGrade
}

func (r *BenchmarkProjectDirectoryResult) Statistics() ai_agent.AgentStatistics {
	return r.AgentStatistics
}

func (t *BenchmarkProjectDirectory) Prompt() string {
	return t.TestPrompt
}

func (t *BenchmarkProjectDirectory) ExpectedAnswer() string {
	return ""
}

func (t *BenchmarkProjectDirectory) Label() string {
	return t.TestLabel
}

func (t *BenchmarkProjectDirectory) ExecuteBenchmark(ctx GavelContext, rootDir string, f *w_go.FeedbackStyle) (AiBenchmarkResult, error) {
	testDir := filepath.Join(rootDir, t.Directory)
	absTestDir, err := filepath.Abs(testDir)
	if err != nil {
		return nil, fmt.Errorf("resolve test directory %q: %w", testDir, err)
	}
	actualPrompt := fmt.Sprintf("Your working directory for this task is:\n%s\n\nPlease look into that directory and perform the following task:\n%s\nAfter you are done, please add a final line with a string 'SUCCESS', if the task was successful.", absTestDir, t.TestPrompt)
	response, err := ctx.Prompt(actualPrompt, promptOptsForAgentStep(absTestDir, ctx, f))
	if err != nil {
		return nil, err
	}

	if len(t.ExpectedResult) == 0 {
		return &BenchmarkProjectDirectoryResult{
			ObtainedGrade: GavelGrade{
				Score:       10,
				Description: "Assumed success if no error was returned.",
			},
			AgentStatistics: response.Statistics(),
		}, nil
	}

	return scoreProjectDirectoryResult(ctx, t, rootDir, response.Statistics(), f)
}

func createProjectDirectoryScoringDescriptionPrompt() string {
	prompt := "You are a grading assistant. You will be given a coding task, file expectations, and the actual file contents after the task was performed. Your task is to grade how well the actual results match the expectations on a scale from 1 to 10. Use the following grading scale:\n\n"
	for _, grade := range grades {
		prompt += fmt.Sprintf("%d: %s\n", grade.Score, grade.Description)
	}
	return prompt
}

func scoreProjectDirectoryResult(ctx GavelContext, test *BenchmarkProjectDirectory, rootDir string, taskStats ai_agent.AgentStatistics, f *w_go.FeedbackStyle) (AiBenchmarkResult, error) {
	f.Printf("%v Ask agent to score the result...\n", f.Emoji(w_go.EmojiScore))

	testDir := filepath.Join(rootDir, test.Directory)
	var expectations strings.Builder
	for _, exp := range test.ExpectedResult {
		filePath := filepath.Join(testDir, exp.File)
		content, err := os.ReadFile(filePath)
		actualContent := "(file does not exist)"
		if err == nil {
			actualContent = string(content)
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("read expected file %q: %w", exp.File, err)
		}
		expectations.WriteString(fmt.Sprintf("\nFile: %s\nExpected changes: %s\nActual file content:\n%s\n", exp.File, exp.Changes, actualContent))
	}

	scoringPrompt := createProjectDirectoryScoringDescriptionPrompt()
	fullPrompt := fmt.Sprintf("%s\n\nTask: %s\nExpectations:%s\nBased on the grading scale above, provide a score from 1 to 10 for how well the actual file contents match the expectations along with a brief explanation.\nThe last line of your answer should start with a string 'FINAL SCORE:' and then contain single number, that represents the score.", scoringPrompt, test.TestPrompt, expectations.String())

	response, err := ctx.Prompt(fullPrompt, ai_agent.PromptOpts(f))
	if err != nil {
		return nil, err
	}
	f.Printf("%v Result score from the agent:\n%s\n", f.Emoji(w_go.EmojiScore), f.FormatAiContent(response.Response(), true))

	scoreValue, err := parseFinalScoreFromResponse(response.Response())
	if err != nil {
		return nil, err
	}

	f.Printf("%v Final Score extracted: %d\n", f.Emoji(w_go.EmojiScore), scoreValue)
	grade, err := GetGrade(scoreValue)
	if err != nil {
		return nil, err
	}

	return &BenchmarkProjectDirectoryResult{
		ObtainedGrade:   grade,
		AgentStatistics: aggregateAgentStatistics(taskStats, response.Statistics()),
	}, nil
}
