/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"os/exec"
	"silabs/wing/w_go"
	"strings"
)

// This file contains Copilot integrations.

const copilotExe = "copilot"

type CopilotAgent struct {
	name string
}

func (c *CopilotAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command(copilotExe, "-p", prompt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (c *CopilotAgent) Version() (string, error) {
	cmd := exec.Command(copilotExe, "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *CopilotAgent) Setup(f *w_go.FeedbackStyle) error {
	return fmt.Errorf("not implemented")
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
