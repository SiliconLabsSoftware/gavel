/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"silabs/wing/w_go"
)

const CURSOR = "cursor"
const COPILOT = "copilot"
const CODEX = "codex"
const CLAUDE = "claude"
const DUMMY = "dummy"

// This are the enabled agents. The first onein the list
// is a default one. The rest of them are enabled.
// Any other agents in the "agents" array that are not
// listed here, exist but are disabled.
var enabledAgents = []string{
	DUMMY,
	CURSOR,
	COPILOT,
	CODEX,
	// CLAUDE, // Disabled for now, because it's blocked by IT.
}

var agents = map[string]func() Agent{
	CURSOR:  createCursorAgent,
	COPILOT: createCopilotAgent,
	CODEX:   createCodexAgent,
	CLAUDE:  createClaudeAgent,
	DUMMY:   createDummyAgent,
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
	return enabledAgents
}

func CreateAgent(name string) (Agent, error) {
	fn, ok := agents[name]
	if !ok {
		return nil, fmt.Errorf("unknown agent: %s", name)
	}

	return fn(), nil
}
