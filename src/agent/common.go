/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"silabs/wing/w_go"
)

type Agent interface {
	Name() string
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
}

func CreateAgent(name string) (Agent, error) {
	switch name {
	case "cursor":
		return createCursorAgent(), nil
	case "copilot":
		return createCopilotAgent(), nil
	default:
		return nil, fmt.Errorf("unknown agent: %s", name)
	}
}
