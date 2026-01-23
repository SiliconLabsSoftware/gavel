/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"silabs/wing/w_go"
	"sort"
)

const CURSOR = "cursor"
const COPILOT = "copilot"
const CODEX = "codex"
const CLAUDE = "claude"
const DUMMY = "dummy"

type ConfiguredAgent struct {
	Name               string
	IsEnabled          bool
	ActivationFunction func() ActiveAgent
}

var agents = map[string]ConfiguredAgent{
	CURSOR: {
		Name:               CURSOR,
		IsEnabled:          true,
		ActivationFunction: activateCursorAgent,
	},
	COPILOT: {
		Name:               COPILOT,
		IsEnabled:          true,
		ActivationFunction: activateCopilotAgent,
	},
	CODEX: {
		Name:               CODEX,
		IsEnabled:          true,
		ActivationFunction: activateCodexAgent,
	},
	CLAUDE: {
		Name:               CLAUDE,
		IsEnabled:          false, // IT is blocking this
		ActivationFunction: activateClaudeAgent,
	},
	DUMMY: {
		Name:               DUMMY,
		IsEnabled:          true,
		ActivationFunction: activateDummyAgent,
	},
}

type ActiveAgent interface {
	Name() string
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
	Version() (string, error)
	Setup(f *w_go.FeedbackStyle) error
}

func DefaultAgent() string {
	return DUMMY
}

func Agent(name string) ConfiguredAgent {
	return agents[name]
}

func AllEnabledAgents() []string {
	keys := make([]string, 0, len(agents))
	for k := range agents {
		if !agents[k].IsEnabled {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func AllAvailableAgents() []string {
	keys := make([]string, 0, len(agents))
	for k := range agents {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func ActivateAgent(name string) (ActiveAgent, error) {
	ca, ok := agents[name]
	if !ok {
		return nil, fmt.Errorf("unknown agent: %s", name)
	}

	return ca.ActivationFunction(), nil
}
