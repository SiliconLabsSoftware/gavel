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
	f.Printf("%v Asking Cursor agent a question:\n%s\n", f.Emoji(w_go.EmojiPointRight), f.FormatAiContent(prompt, false))
	cmd := exec.Command("agent", "-p", prompt)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	answer := string(out)
	f.Printf("%v Received an answer from Cursor Agent:\n%s\n", f.Emoji(w_go.EmojiPointLeft), f.FormatAiContent(answer, true))
	return answer, nil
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
