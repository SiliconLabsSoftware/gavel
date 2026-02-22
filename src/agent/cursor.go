/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"silabs/wing/w_dev"
	"silabs/wing/w_go"
	"strings"
)

// This file contains Cursor integrations.

const cursorSetupUrl = "https://cursor.com/install"

type CursorAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *CursorAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *CursorAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *CursorAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(prompt, "", f)
}

func (c *CursorAgent) infer(prompt string, workingDirectory string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "-p", prompt)
	if workingDirectory != "" {
		cmd.Dir = workingDirectory
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	answer := string(out)
	return answer, nil
}

func (c *CursorAgent) Name() string {
	return c.name
}

func (c *CursorAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(cursorSetupUrl)
}

func (c *CursorAgent) Version() (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// cursorMcpConfig matches the structure of ~/.cursor/mcp.json
type cursorMcpConfig struct {
	McpServers map[string]cursorMcpServerEntry `json:"mcpServers"`
}

type cursorMcpServerEntry struct {
	URL     string   `json:"url"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func (c *CursorAgent) ListMcpServers() ([]*McpServer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".cursor", "mcp.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []*McpServer{}, nil
		}
		return nil, err
	}
	var cfg cursorMcpConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	var out []*McpServer
	for _, entry := range cfg.McpServers {
		if entry.URL != "" {
			out = append(out, &McpServer{Type: "http", Url: entry.URL})
			continue
		}
		if entry.Command != "" {
			cmd := entry.Command
			if len(entry.Args) > 0 {
				cmd = cmd + " " + strings.Join(entry.Args, " ")
			}
			out = append(out, &McpServer{Type: "stdin", Command: cmd})
		}
	}
	return out, nil
}

func activateCursorAgent(ca ConfiguredAgent) ActiveAgent {
	x := &CursorAgent{
		name:            "Cursor",
		configuredAgent: ca,
	}
	return x
}
