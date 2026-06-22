/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// RawAssertion is the JSON shape for one assertion entry in a suite file.
type RawAssertion struct {
	Type      string `json:"type"`
	Label     string `json:"label"`
	File      string `json:"file,omitempty"`
	Directory string `json:"directory,omitempty"`
	Command   string `json:"command,omitempty"`
}

// AssertionResult is the outcome of running a single pass/fail assertion.
type AssertionResult interface {
	Passed() bool
	Message() string
	ExecutionError() error
}

// Assertion is a non-graded check run after benchmarks (e.g. file exists on disk).
type Assertion interface {
	Label() string
	Type() string
	Execute(rootDirectory string, f *w_go.FeedbackStyle) AssertionResult
}

type assertionEvalResult struct {
	passed  bool
	message string
	err     error
}

func (r *assertionEvalResult) Passed() bool {
	return r.passed
}

func (r *assertionEvalResult) Message() string {
	return r.message
}

func (r *assertionEvalResult) ExecutionError() error {
	return r.err
}

func parseRawAssertion(raw RawAssertion) (Assertion, error) {
	switch raw.Type {
	case "file-exists":
		if raw.File == "" {
			return nil, fmt.Errorf("file-exists assertion %q: missing file", raw.Label)
		}
		return &AssertionFileExists{
			TestLabel: raw.Label,
			FilePath:  raw.File,
		}, nil
	case "execute-success":
		if raw.Directory == "" {
			return nil, fmt.Errorf("execute-success assertion %q: missing directory", raw.Label)
		}
		if raw.Command == "" {
			return nil, fmt.Errorf("execute-success assertion %q: missing command", raw.Label)
		}
		return &AssertionExecuteSuccess{
			TestLabel: raw.Label,
			Directory: raw.Directory,
			Command:   raw.Command,
		}, nil
	default:
		return nil, fmt.Errorf("unknown assertion type %q", raw.Type)
	}
}

func (rjs *RawJsonSuite) AssertionCount() int {
	return len(rjs.AssertionTests)
}

func (rjs *RawJsonSuite) Assertions() ([]Assertion, error) {
	assertions := make([]Assertion, 0, len(rjs.AssertionTests))
	for _, raw := range rjs.AssertionTests {
		a, err := parseRawAssertion(raw)
		if err != nil {
			return nil, err
		}
		assertions = append(assertions, a)
	}
	return assertions, nil
}
