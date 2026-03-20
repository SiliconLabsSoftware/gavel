/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"silabs/gavel/agent"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// GavelContext is the interface for interacting with the gavel validation context
type GavelContext interface {
	SetupAgent(f *w_go.FeedbackStyle, force bool) error
	AddResult(test AiTest, grade GavelGrade)
	ReportErrorResult(test AiTest, err error)
	Version() (string, error)
	AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error)
	RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error)
	AverageScore() float64
	NumTests() int
	Errors() []string
}

// GavelContextImplementation is the concrete implementation of GavelContext
type GavelContextImplementation struct {
	agent     agent.ActiveAgent
	errors    []string
	sumScores int
	numTests  int
}

// Raw JSON of a suite
type RawJsonSuite struct {
	Root        string
	Id          string                 `json:"id"`
	Description string                 `json:"description"`
	QATests     []QAndATest            `json:"q-and-a"`
	DirTest     []ProjectDirectoryTest `json:"project-directory"`
}

func (rjs *RawJsonSuite) RootPath() string {
	return rjs.Root
}

func (rjs *RawJsonSuite) SuiteId() string {
	return rjs.Id
}

func (rjs *RawJsonSuite) SuiteDescription() string {
	return rjs.Description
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
	SuiteId() string
	SuiteDescription() string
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
	Run(ctx GavelContext, f *w_go.FeedbackStyle) (AiTestResult, error)
}
