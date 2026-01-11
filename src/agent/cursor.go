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

type CursorAgent struct {
	name string
}

func (c *CursorAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command("agent", "-p", prompt)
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

func createCursorAgent() Agent {
	x := &CursorAgent{
		name: "Cursor",
	}
	return x
}
