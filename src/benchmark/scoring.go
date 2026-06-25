/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package benchmark

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var finalScoreNumberPattern = regexp.MustCompile(`\d+`)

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

func GetGrade(score int) (GavelGrade, error) {
	for _, grade := range grades {
		if grade.Score == score {
			return grade, nil
		}
	}
	return GavelGrade{}, fmt.Errorf("invalid score: %d", score)
}

const gradingOnlyConstraints = "Important: You are grading only. Do not use tools, run commands, read files, search the filesystem, create, modify, or build anything. The task was already performed by another agent; grade only the evidence provided below. If a file is shown as \"(file does not exist)\", treat it as missing evidence — do not attempt to create, fix, or complete the task."

func appendGradingScale(prompt *strings.Builder) {
	prompt.WriteString("Use the following grading scale:\n\n")
	for _, grade := range grades {
		prompt.WriteString(fmt.Sprintf("%d: %s\n", grade.Score, grade.Description))
	}
}

func createScoringDescriptionPrompt() string {
	var prompt strings.Builder
	prompt.WriteString("You are a grading assistant. You will be given a question, an expected answer, and an actual answer. Your task is to grade the actual answer on a scale from 1 to 10 based on how well it matches the expected answer.\n\n")
	prompt.WriteString(gradingOnlyConstraints)
	prompt.WriteString("\n\n")
	appendGradingScale(&prompt)
	return prompt.String()
}

func createProjectDirectoryScoringDescriptionPrompt() string {
	var prompt strings.Builder
	prompt.WriteString("You are a grading assistant. You will be given a coding task, file expectations, and the actual file contents after the task was performed. Your task is to grade how well the actual results match the expectations on a scale from 1 to 10.\n\n")
	prompt.WriteString(gradingOnlyConstraints)
	prompt.WriteString("\n\n")
	appendGradingScale(&prompt)
	return prompt.String()
}

func parseFinalScoreFromResponse(response string) (int, error) {
	lines := strings.Split(response, "\n")
	var finalScoreLine string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "FINAL SCORE:") {
			finalScoreLine = lines[i]
			break
		}
	}
	if finalScoreLine == "" {
		return 0, fmt.Errorf("could not find FINAL SCORE in the response")
	}
	scoreIdx := strings.Index(finalScoreLine, "FINAL SCORE:")
	if scoreIdx < 0 {
		return 0, fmt.Errorf("invalid FINAL SCORE format")
	}
	scoreText := strings.TrimSpace(finalScoreLine[scoreIdx+len("FINAL SCORE:"):])
	scoreDigits := finalScoreNumberPattern.FindString(scoreText)
	if scoreDigits == "" {
		return 0, fmt.Errorf("invalid score value: no number found in %q", scoreText)
	}
	scoreValue, err := strconv.ParseInt(scoreDigits, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid score value: %v", err)
	}
	if scoreValue < 1 || scoreValue > 10 {
		return 0, fmt.Errorf("score value out of range: %d", scoreValue)
	}
	return int(scoreValue), nil
}
