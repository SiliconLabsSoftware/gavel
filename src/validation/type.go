/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"silabs/gavel/agent"
	"silabs/wing/w_go"
)

type GavelContext struct {
	agent     agent.ActiveAgent
	errors    []string
	sumScores int
	numTests  int
}

// Raw JSON of a suite
type RawJsonSuite struct {
	Root    string
	QATests []QAndATest            `json:"q-and-a"`
	DirTest []ProjectDirectoryTest `json:"project-directory"`
}

func (rjs *RawJsonSuite) RootPath() string {
	return rjs.Root
}

func (rjs *RawJsonSuite) TestCount() int {
	return len(rjs.QATests) + len(rjs.DirTest)
}

func (rjs *RawJsonSuite) Tests() []AiTest {
	var tests []AiTest
	for i := range rjs.QATests {
		tests = append(tests, &rjs.QATests[i])
	}
	for i := range rjs.DirTest {
		tests = append(tests, &rjs.DirTest[i])
	}
	return tests
}

// Suite of tests. Simply a collection of tests.
type Suite interface {
	RootPath() string
	Tests() []AiTest
	TestCount() int
}

// Indivitual test interface.
type AiTestResult interface {
	Grade() GavelGrade // The grade returned
}

type AiTest interface {
	Prompt() string
	ExpectedAnswer() string
	Label() string
	Run(ctx *GavelContext, f *w_go.FeedbackStyle) (AiTestResult, error)
}
