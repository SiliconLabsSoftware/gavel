/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// An individual test representing a simple question and answer. A pointer to this struct is an AiBenchmark interface.
//
// Implements AiBenchmark interface.
type BenchmarkQAndA struct {
	TestLabel      string `json:"label"`
	TestPrompt     string `json:"question"`
	ExpectedOutput string `json:"expected"`
}

// Implements AiBenchmarkResult interface.
type BenchmarkQAndAResult struct {
	ObtainedAnswer  string
	ObtainedGrade   GavelGrade
	AgentStatistics ai_agent.AgentStatistics `json:"agent_statistics,omitempty"`
}

func (r *BenchmarkQAndAResult) Grade() GavelGrade {
	return r.ObtainedGrade
}

func (r *BenchmarkQAndAResult) Statistics() ai_agent.AgentStatistics {
	return r.AgentStatistics
}

func (t *BenchmarkQAndA) Prompt() string {
	return t.TestPrompt
}

func (t *BenchmarkQAndA) ExpectedAnswer() string {
	return t.ExpectedOutput
}

func (t *BenchmarkQAndA) Label() string {
	return t.TestLabel
}

func (t *BenchmarkQAndA) ExecuteBenchmark(ctx GavelContext, rootDirectory string, f *w_go.FeedbackStyle) (AiBenchmarkResult, error) {

	// First perform the actual inference.
	answer, err := ctx.Prompt(t.Prompt(), promptOptsForAgentStep(rootDirectory, ctx, f))
	if err != nil {
		return nil, err
	}

	// Then score the result.
	return scoreResult(ctx, t, answer.Response(), f)
}

func scoreResult(ctx GavelContext, test AiBenchmark, answer string, f *w_go.FeedbackStyle) (AiBenchmarkResult, error) {
	f.Printf("%v Ask agent to score the answer...\n", f.Emoji(w_go.EmojiScore))

	scoringPrompt := createScoringDescriptionPrompt()
	fullPrompt := fmt.Sprintf("%s\n\nQuestion: %s\nExpected Answer: %s\nActual Answer: %s\n\nBased on the grading scale above, provide a score from 1 to 10 for the actual answer along with a brief explanation.\nThe last line of your answer should start with a string 'FINAL SCORE:' and then contain single number, that represents the score.", scoringPrompt, test.Prompt(), test.ExpectedAnswer(), answer)

	response, err := ctx.Prompt(fullPrompt, ai_agent.PromptOpts(f))
	if err != nil {
		return nil, err
	}
	f.Printf("%v Answer score from the agent:\n%s\n", f.Emoji(w_go.EmojiScore), f.FormatAiContent(response.Response(), true))

	scoreValue, err := parseFinalScoreFromResponse(response.Response())
	if err != nil {
		return nil, err
	}

	f.Printf("%v Final Score extracted: %d\n", f.Emoji(w_go.EmojiScore), scoreValue)
	grade, err := GetGrade(scoreValue)
	if err != nil {
		return nil, err
	}

	result := &BenchmarkQAndAResult{
		ObtainedAnswer:  answer,
		ObtainedGrade:   grade,
		AgentStatistics: response.Statistics(),
	}
	return result, nil
}
