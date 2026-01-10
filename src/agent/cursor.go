/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"os/exec"
)

// This file contains Cursor integrations.

type CursorAgent struct {
	name string
}

func (c *CursorAgent) AskQuestion(prompt string) (string, error) {
	cmd := exec.Command("agent", "-p", prompt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (c *CursorAgent) Name() string {
	return c.name
}

func CreateCursorAgent() Agent {
	x := &CursorAgent{
		name: "Cursor",
	}
	return x
}
