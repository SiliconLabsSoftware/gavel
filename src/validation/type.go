/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import "silabs/gavel/agent"

type GavelContext struct {
	agent     agent.ActiveAgent
	errors    []string
	sumScores int
	numTests  int
}

// Suite of tests. Simply a collection of tests.
type Suite struct {
	Tests []AiTest
}

// Indivitual test interface.
type AiTest interface {
	Prompt() string
	ExpectedAnswer() string
	Label() string
}

// An individual test representing a simple question and answer. A pointer to this struct is an AiTest interface.
type QAndATest struct {
	testLabel string
	question  string
	expected  string
}

func (t *QAndATest) Prompt() string {
	return t.question
}

func (t *QAndATest) ExpectedAnswer() string {
	return t.expected
}

func (t *QAndATest) Label() string {
	return t.testLabel
}
