/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"errors"
	"os/exec"
	"silabs/wing/w_go"
	"strings"
)

type CodexAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (c *CodexAgent) ConfiguredAgent() ConfiguredAgent {
	return c.configuredAgent
}

func (c *CodexAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(task, directory, f)
}

func (c *CodexAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return c.infer(prompt, "", f)
}

func (c *CodexAgent) infer(prompt string, workingDir string, f *w_go.FeedbackStyle) (string, error) {

	cmd := exec.Command(c.configuredAgent.Binary, "exec", prompt)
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

func (c *CodexAgent) Name() string {
	return c.name
}

func (c *CodexAgent) Setup(f *w_go.FeedbackStyle) error {
	cmd := exec.Command("npm", "install", "-g", "@openai/codex")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return err
	}
	f.Printf("%s\n", string(out))
	return nil
}

func (c *CodexAgent) Version() (string, error) {
	cmd := exec.Command(c.configuredAgent.Binary, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *CodexAgent) ListMcpServers() ([]*McpServer, error) {
	return nil, errors.New("Not implemented")
}

func (c *CodexAgent) AddMcpServer(name string, server *McpServer) error {
	return errors.New("Not implemented")
}

func activateCodexAgent(ca ConfiguredAgent) ActiveAgent {
	x := &CodexAgent{
		name:            "Codex",
		configuredAgent: ca,
	}
	return x
}
