/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// AssertionFileExists checks that a file exists relative to the suite root directory.
type AssertionFileExists struct {
	TestLabel string
	FilePath  string
}

func (a *AssertionFileExists) Label() string {
	return a.TestLabel
}

func (a *AssertionFileExists) Type() string {
	return "file-exists"
}

func (a *AssertionFileExists) Execute(rootDirectory string, f *w_go.FeedbackStyle) AssertionResult {
	fullPath := filepath.Join(rootDirectory, a.FilePath)
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &assertionEvalResult{
				passed:  false,
				message: fmt.Sprintf("file does not exist: %s", a.FilePath),
			}
		}
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("failed to check file %s", a.FilePath),
			err:     err,
		}
	}
	if info.IsDir() {
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("path exists but is a directory, not a file: %s", a.FilePath),
		}
	}
	return &assertionEvalResult{
		passed:  true,
		message: fmt.Sprintf("file exists: %s", a.FilePath),
	}
}
