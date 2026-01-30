/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import "silabs/wing/w_go"

// An individual test representing a simple question and answer. A pointer to this struct is an AiTest interface.
type QAndATest struct {
	TestLabel      string `json:"label"`
	TestPrompt     string `json:"question"`
	ExpectedOutput string `json:"expected"`
}

func (t *QAndATest) Prompt() string {
	return t.TestPrompt
}

func (t *QAndATest) ExpectedAnswer() string {
	return t.ExpectedOutput
}

func (t *QAndATest) Label() string {
	return t.TestLabel
}

func (t *QAndATest) Run(ctx *GavelContext, f *w_go.FeedbackStyle) error {
	answer, err := ctx.AskQuestion(t.Prompt(), f)
	if err != nil {
		return err
	}
	return ctx.ScoreResult(t, answer, f)
}
