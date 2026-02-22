/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"errors"
	"os/exec"
	"silabs/wing/w_dev"
	"silabs/wing/w_go"
	"strings"
)

const claudeSetupUrl = "https://claude.ai/install.sh"

type ClaudeAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *ClaudeAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *ClaudeAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *ClaudeAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(prompt, "", f)
}

func (c *ClaudeAgent) infer(prompt string, workingDirectory string, f *w_go.FeedbackStyle) (string, error) {
	return "", nil
}

func (c *ClaudeAgent) Name() string {
	return c.name
}

func (c *ClaudeAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(claudeSetupUrl)
}

func (c *ClaudeAgent) Version() (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *ClaudeAgent) ListMcpServers() ([]*McpServer, error) {
	return nil, errors.New("Not implemented")
}

func (c *ClaudeAgent) AddMcpServer(name string, server *McpServer) error {
	return errors.New("Not implemented")
}

func activateClaudeAgent(ca ConfiguredAgent) ActiveAgent {
	x := &ClaudeAgent{
		name:            "Claude",
		configuredAgent: ca,
	}
	return x
}
