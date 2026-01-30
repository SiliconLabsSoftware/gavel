/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package validation

import (
	"fmt"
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

func GetGrade(score int) (GavelGrade, error) {
	for _, grade := range grades {
		if grade.Score == score {
			return grade, nil
		}
	}
	return GavelGrade{}, fmt.Errorf("invalid score: %d", score)
}
