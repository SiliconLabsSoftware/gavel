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

// This file contains Cursor integrations.

const cursorExe = "agent"

type CursorAgent struct {
	name string
}

func (c *CursorAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	cmd := exec.Command(cursorExe, "-p", prompt)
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
	return fmt.Errorf("not implemented")
}

func (c *CursorAgent) Version() (string, error) {
	cmd := exec.Command(cursorExe, "-v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func createCursorAgent() Agent {
	x := &CursorAgent{
		name: "Cursor",
	}
	return x
}
