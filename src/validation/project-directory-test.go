/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"fmt"
	"silabs/wing/w_go"
)

// A test represing a coding task. A pointer to this struct is an AiTest interface.

type ProjectDirectoryTestExpectations struct {
	File    string `json:"file"`
	Changes string `json:"changes"`
}

type ProjectDirectoryTest struct {
	TestLabel      string                             `json:"label"`
	Directory      string                             `json:"directory"`
	TestPrompt     string                             `json:"question"`
	ExpectedResult []ProjectDirectoryTestExpectations `json:"expected"`
}

func (t *ProjectDirectoryTest) Prompt() string {
	return t.TestPrompt
}

func (t *ProjectDirectoryTest) ExpectedAnswer() string {
	return ""
}

func (t *ProjectDirectoryTest) Label() string {
	return t.TestLabel
}

func (t *ProjectDirectoryTest) Run(ctx *GavelContext, f *w_go.FeedbackStyle) (AiTestResult, error) {
	return nil, fmt.Errorf("Not implemented yet.")
}
