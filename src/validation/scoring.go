/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package validation

import (
	"fmt"
	"silabs/wing/w_go"
	"strconv"
	"strings"
)

// Each grade has a score of 1-10, and a description of what that score means.
type GavelGrade struct {
	Score       int
	Description string
}

var grades = []GavelGrade{
	{1, "Completely incorrect answer."},
	{2, "Mostly incorrect answer with minor correct elements."},
	{3, "Partially correct answer but misses key points."},
	{4, "Somewhat correct answer but lacks depth."},
	{5, "Adequate answer with room for improvement."},
	{6, "Good answer with minor inaccuracies."},
	{7, "Very good answer with solid understanding."},
	{8, "Excellent answer with thorough explanation."},
	{9, "Near perfect answer with exceptional insight."},
	{10, "Perfect answer that fully meets the expectations."},
}

func CreateScoringDescriptionPrompt() string {
	prompt := "You are a grading assistant. You will be given a question, an expected answer, and an actual answer. Your task is to grade the actual answer on a scale from 1 to 10 based on how well it matches the expected answer. Use the following grading scale:\n\n"
	for _, grade := range grades {
		prompt += fmt.Sprintf("%d: %s\n", grade.Score, grade.Description)
	}
	return prompt
}

func (context *GavelContext) ScoreResult(test AiTest, answer string, f *w_go.FeedbackStyle) error {
	f.Printf("%v Scoring the answer...\n", f.Emoji(w_go.EmojiScore))

	scoringPrompt := CreateScoringDescriptionPrompt()
	fullPrompt := fmt.Sprintf("%s\n\nQuestion: %s\nExpected Answer: %s\nActual Answer: %s\n\nBased on the grading scale above, provide a score from 1 to 10 for the actual answer along with a brief explanation.\nThe last line of your answer should start with a string 'FINAL SCORE:' and then contain single number, that represents the score.", scoringPrompt, test.Prompt(), test.ExpectedAnswer(), answer)

	scoreStr, err := context.agent.AskQuestion(fullPrompt, f)
	if err != nil {
		return err
	}
	f.Printf("%v Scoring answer:\n %s\n", f.Emoji(w_go.EmojiScore), f.FormatAiContent(scoreStr, true))

	lines := strings.Split(scoreStr, "\n")
	var finalScoreLine string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "FINAL SCORE:") {
			finalScoreLine = lines[i]
			break
		}
	}
	if finalScoreLine == "" {
		return fmt.Errorf("could not find FINAL SCORE in the response")
	}
	scoreParts := strings.Split(finalScoreLine, ":")
	if len(scoreParts) != 2 {
		return fmt.Errorf("invalid FINAL SCORE format")
	}
	scoreValue, err := strconv.ParseInt(strings.TrimSpace(scoreParts[1]), 10, 32)
	if err != nil {
		return fmt.Errorf("invalid score value: %v", err)
	}
	if scoreValue < 1 || scoreValue > 10 {
		return fmt.Errorf("score value out of range: %d", scoreValue)
	}

	f.Printf("%v Final Score extracted: %d\n", f.Emoji(w_go.EmojiScore), scoreValue)
	context.AddResult(test, int(scoreValue))

	return nil
}
