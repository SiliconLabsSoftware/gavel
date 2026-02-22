/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"errors"
	"os"
	"os/exec"
	"path"
	"silabs/wing/w_dev"
	"silabs/wing/w_go"
	"strings"
)

// This file contains Open Code integrations.
// Install: curl -fsSL https://opencode.ai/install | bash

const opencodeSetupUrl = "https://opencode.ai/install"

type OpenCodeAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *OpenCodeAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *OpenCodeAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *OpenCodeAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(prompt, "", f)
}

func (c *OpenCodeAgent) infer(prompt string, workingDir string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "-p", prompt)
	if workingDir != "" {
		cmd.Dir = workingDir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	answer := string(out)
	return answer, nil
}

func (c *OpenCodeAgent) Name() string {
	return c.name
}

func (c *OpenCodeAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(opencodeSetupUrl)
}

func (c *OpenCodeAgent) fullBinaryPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return c.configuredAgent.Binary
	}
	return path.Join(home, ".opencode", "bin", c.configuredAgent.Binary)
}

func (c *OpenCodeAgent) Version() (string, error) {
	cmd := exec.Command(c.fullBinaryPath(), "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *OpenCodeAgent) ListMcpServers() ([]*McpServer, error) {
	return nil, errors.New("Not implemented")
}

func (c *OpenCodeAgent) AddMcpServer(name string, server *McpServer) error {
	return errors.New("Not implemented")
}

func activateOpenCodeAgent(ca ConfiguredAgent) ActiveAgent {
	x := &OpenCodeAgent{
		name:            "Open Code",
		configuredAgent: ca,
	}
	return x
}
