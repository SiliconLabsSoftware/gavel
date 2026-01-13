/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import "silabs/wing/w_go"

type DummyAgent struct {
	name string
}

func (d *DummyAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	return "I don't really know. Why are you asking me this?", nil
}

func (d *DummyAgent) Name() string {
	return d.name
}

func (d *DummyAgent) Version() (string, error) {
	return "0.0.1", nil
}

func createDummyAgent() Agent {
	x := &DummyAgent{
		name: "Dummy",
	}
	return x
}
