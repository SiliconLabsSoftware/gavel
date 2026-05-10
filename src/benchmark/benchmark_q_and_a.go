/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"
	"strconv"
	"strings"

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

func createScoringDescriptionPrompt() string {
	prompt := "You are a grading assistant. You will be given a question, an expected answer, and an actual answer. Your task is to grade the actual answer on a scale from 1 to 10 based on how well it matches the expected answer. Use the following grading scale:\n\n"
	for _, grade := range grades {
		prompt += fmt.Sprintf("%d: %s\n", grade.Score, grade.Description)
	}
	return prompt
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

	lines := strings.Split(response.Response(), "\n")
	var finalScoreLine string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "FINAL SCORE:") {
			finalScoreLine = lines[i]
			break
		}
	}
	if finalScoreLine == "" {
		return nil, fmt.Errorf("could not find FINAL SCORE in the response")
	}
	scoreParts := strings.Split(finalScoreLine, ":")
	if len(scoreParts) != 2 {
		return nil, fmt.Errorf("invalid FINAL SCORE format")
	}
	scoreValue, err := strconv.ParseInt(strings.TrimSpace(scoreParts[1]), 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid score value: %v", err)
	}
	if scoreValue < 1 || scoreValue > 10 {
		return nil, fmt.Errorf("score value out of range: %d", scoreValue)
	}

	f.Printf("%v Final Score extracted: %d\n", f.Emoji(w_go.EmojiScore), scoreValue)
	grade, err := GetGrade(int(scoreValue))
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
