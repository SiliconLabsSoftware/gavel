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

// This file contains Copilot integrations.

const copilotSetupUrl = "https://gh.io/copilot-install"

type CopilotAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *CopilotAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *CopilotAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *CopilotAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(prompt, "", f)
}

func (c *CopilotAgent) infer(prompt string, workingDirectory string, f *w_go.FeedbackStyle) (string, error) {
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

func (c *CopilotAgent) Version() (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *CopilotAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(copilotSetupUrl)
}

func (c *CopilotAgent) Name() string {
	return c.name
}

func (c *CopilotAgent) ListMcpServers() ([]*McpServer, error) {
	return nil, errors.New("Not implemented")
}

func (c *CopilotAgent) AddMcpServer(name string, server *McpServer) error {
	return errors.New("Not implemented")
}

func activateCopilotAgent(ca ConfiguredAgent) ActiveAgent {
	x := &CopilotAgent{
		name:            "Github Copilot",
		configuredAgent: ca,
	}
	return x
}
