/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"
)

const maxCommandOutputLen = 2000

// AssertionExecuteSuccess runs a shell command in a directory and passes on exit code 0.
type AssertionExecuteSuccess struct {
	TestLabel string
	Directory string
	Command   string
}

func (a *AssertionExecuteSuccess) Label() string {
	return a.TestLabel
}

func (a *AssertionExecuteSuccess) Type() string {
	return "execute-success"
}

func (a *AssertionExecuteSuccess) Execute(rootDirectory string, f *w_go.FeedbackStyle) AssertionResult {
	workDir := filepath.Join(rootDirectory, a.Directory)
	info, err := os.Stat(workDir)
	if err != nil {
		if os.IsNotExist(err) {
			return &assertionEvalResult{
				passed:  false,
				message: fmt.Sprintf("directory does not exist: %s", a.Directory),
			}
		}
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("failed to access directory %s", a.Directory),
			err:     err,
		}
	}
	if !info.IsDir() {
		return &assertionEvalResult{
			passed:  false,
			message: fmt.Sprintf("path is not a directory: %s", a.Directory),
		}
	}

	cmd := exec.Command("sh", "-c", a.Command)
	cmd.Dir = workDir
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err = cmd.Run()
	if err == nil {
		return &assertionEvalResult{
			passed:  true,
			message: fmt.Sprintf("command succeeded in %s: %s", a.Directory, a.Command),
		}
	}

	exitCode := -1
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		exitCode = exitErr.ExitCode()
	}

	msg := fmt.Sprintf("command failed in %s (exit %d): %s", a.Directory, exitCode, a.Command)
	if out := strings.TrimSpace(truncateCommandOutput(output.String())); out != "" {
		msg += "; output: " + out
	}
	return &assertionEvalResult{
		passed:  false,
		message: msg,
		err:     err,
	}
}

func truncateCommandOutput(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxCommandOutputLen {
		return s
	}
	return s[:maxCommandOutputLen] + "..."
}
