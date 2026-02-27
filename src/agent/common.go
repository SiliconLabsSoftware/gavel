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
const OPENCODE = "opencode"
const DUMMY = "dummy"

type ConfiguredAgent struct {
	Name               string
	Url                string
	Binary             string
	IsEnabled          bool
	ActivationFunction func(ca ConfiguredAgent) ActiveAgent
}

var agents = map[string]ConfiguredAgent{
	CURSOR: {
		Name:               "Cursor CLI agent",
		Url:                "https://cursor.com/cli",
		Binary:             "agent",
		IsEnabled:          true,
		ActivationFunction: activateCursorAgent,
	},
	COPILOT: {
		Name:               "Github Copilot CLI agent",
		Url:                "https://github.com/features/copilot/cli",
		Binary:             "copilot",
		IsEnabled:          true,
		ActivationFunction: activateCopilotAgent,
	},
	CODEX: {
		Name:               "OpenAI Codex CLI agent",
		Url:                "https://developers.openai.com/codex/cli/",
		Binary:             "codex",
		IsEnabled:          true,
		ActivationFunction: activateCodexAgent,
	},
	CLAUDE: {
		Name:               "Anthropic Claude CLI agent",
		Url:                "https://code.claude.com/docs/en/cli-reference",
		Binary:             "claude",
		IsEnabled:          true, // IT is blocking this
		ActivationFunction: activateClaudeAgent,
	},
	OPENCODE: {
		Name:               "Open Code CLI agent",
		Url:                "https://opencode.ai/install",
		Binary:             "opencode",
		IsEnabled:          true, // IT is blocking this
		ActivationFunction: activateOpenCodeAgent,
	},
	DUMMY: {
		Name:               "Dummy agent, village idiot",
		Url:                "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Binary:             "<none, used for testing>",
		IsEnabled:          true,
		ActivationFunction: activateDummyAgent,
	},
}

// McpServerType is the transport type of an MCP server.
type McpServerType string

const (
	HTTP  McpServerType = "http"
	STDIN McpServerType = "stdin"
)

// McpServer represents an MCP (Model Context Protocol) server.
// Type is HTTP or STDIN. For HTTP, Url is set; for STDIN, Command is set.
// Name is the key in the agent's mcp config (e.g. in Cursor's mcp.json).
type McpServer struct {
	Name     string
	Type     McpServerType
	Url      string // for type HTTP
	Command  string // for type STDIN
	ApiToken string // if set, sent as "Authorization: Bearer <token>" header for HTTP servers
}

// bearerTokenFromHeaders extracts a Bearer token from an Authorization header.
func bearerTokenFromHeaders(headers map[string]string) string {
	if auth, ok := headers["Authorization"]; ok {
		const prefix = "Bearer "
		if len(auth) > len(prefix) && auth[:len(prefix)] == prefix {
			return auth[len(prefix):]
		}
	}
	return ""
}

// bearerHeaders returns a headers map with the Authorization Bearer header, or nil.
func bearerHeaders(token string) map[string]string {
	if token == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + token}
}

type ActiveAgent interface {
	Name() string
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
	RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error)
	Version() (string, error)
	Setup(f *w_go.FeedbackStyle) error
	ConfiguredAgent() ConfiguredAgent
	ListMcpServers() ([]*McpServer, error)
	AddMcpServer(name string, server *McpServer) error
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

	return ca.ActivationFunction(ca), nil
}
