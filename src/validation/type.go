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
	testLabel      string
	testPrompt     string
	expectedOutput string
}

func (t *QAndATest) Prompt() string {
	return t.testPrompt
}

func (t *QAndATest) ExpectedAnswer() string {
	return t.expectedOutput
}

func (t *QAndATest) Label() string {
	return t.testLabel
}

// A test represing a coding task. A pointer to this struct is an AiTest interface.
type CodingTest struct {
	testLabel      string
	taskPrompt     string
	expectedOutput string
}

func (t *CodingTest) Prompt() string {
	return t.taskPrompt
}

func (t *CodingTest) ExpectedAnswer() string {
	return t.expectedOutput
}

func (t *CodingTest) Label() string {
	return t.testLabel
}
