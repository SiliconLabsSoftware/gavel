/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"os/exec"
	"silabs/wing/w_go"
	"strings"
)

const codexExe = "codex"

type CodexAgent struct {
	name string
}

func (c *CodexAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return "", nil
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
	cmd := exec.Command(codexExe, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func activateCodexAgent() ActiveAgent {
	x := &CodexAgent{
		name: "Codex",
	}
	return x
}
