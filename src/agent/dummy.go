/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

import (
	"fmt"
	"math/rand"
	"silabs/wing/w_go"
	"strings"
)

type DummyAgent struct {
	name            string
	configuredAgent ConfiguredAgent
}

func (d *DummyAgent) ConfiguredAgent() ConfiguredAgent {
	return d.configuredAgent
}

func (d *DummyAgent) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	return "I can stare at this all I want, but I will produce nothing. I am after all a village idiot!", nil
}

// This is obviously not a real agent, but it's useful for testing and development.
func (d *DummyAgent) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	if strings.Contains(prompt, "start with a string 'FINAL SCORE:'") {
		score := rand.Intn(10) + 1
		return fmt.Sprintf("Looks like you're asking me for a score, so I'll give you a random one:\n FINAL SCORE: %d\n", score), nil
	} else {
		return "I don't really know. Why are you asking me this?", nil
	}
}

func (d *DummyAgent) Name() string {
	return d.name
}

func (d *DummyAgent) Version() (string, error) {
	return "0.0.1", nil
}

func (c *DummyAgent) Setup(f *w_go.FeedbackStyle) error {
	f.Printf("There is no setup for the %s agent.\n", c.name)
	return nil
}

func (d *DummyAgent) ListMcpServers() ([]*McpServer, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (d *DummyAgent) AddMcpServer(name string, server *McpServer) error {
	return fmt.Errorf("Not implemented")
}

func activateDummyAgent(ca ConfiguredAgent) ActiveAgent {
	x := &DummyAgent{
		name:            "Village idiot",
		configuredAgent: ca,
	}
	return x
}
