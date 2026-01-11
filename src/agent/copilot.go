/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"os/exec"
	"silabs/wing/w_go"
)

// This file contains Cursor integrations.

type CopilotAgent struct {
	name string
}

func (c *CopilotAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command("copilot", "-p", prompt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (c *CopilotAgent) Name() string {
	return c.name
}

func createCopilotAgent() Agent {
	x := &CopilotAgent{
		name: "Github Copilot",
	}
	return x
}
