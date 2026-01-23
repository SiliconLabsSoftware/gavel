/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"os/exec"
	"silabs/wing/w_dev"
	"silabs/wing/w_go"
	"strings"
)

const claudeExe = "claude"
const claudeSetupUrl = "https://claude.ai/install.sh"

type ClaudeAgent struct {
	name string
}

func (c *ClaudeAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return "", nil
}

func (c *ClaudeAgent) Name() string {
	return c.name
}

func (c *ClaudeAgent) Setup(f *w_go.FeedbackStyle) error {
	return w_dev.CurlAndPipeToShell(claudeSetupUrl)
}

func (c *ClaudeAgent) Version() (string, error) {
	cmd := exec.Command(claudeExe, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func activateClaudeAgent() ActiveAgent {
	x := &ClaudeAgent{
		name: "Claude",
	}
	return x
}
