/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"silabs/wing/w_go"
)

var agents = map[string]func() Agent{
	"cursor":  createCursorAgent,
	"copilot": createCopilotAgent,
	"codex":   createCodexAgent,
	"claude":  createClaudeAgent,
	"dummy":   createDummyAgent,
}

type Agent interface {
	Name() string
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
	Version() (string, error)
	Setup(f *w_go.FeedbackStyle) error
}

func DefaultAgent() string {
	return "dummy"
}

func AllAgents() []string {
	names := make([]string, 0, len(agents))
	for name := range agents {
		names = append(names, name)
	}
	return names
}

func CreateAgent(name string) (Agent, error) {
	fn, ok := agents[name]
	if !ok {
		return nil, fmt.Errorf("unknown agent: %s", name)
	}

	return fn(), nil
}
