/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import "silabs/wing/w_go"

type Agent interface {
	Name() string
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
}

func CreateDefaultAgent() (Agent, error) {
	return CreateCursorAgent(), nil
}
