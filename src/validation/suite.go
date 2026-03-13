/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"silabs/gavel/agent"
	"silabs/wing/w_go"
)

func (ctx *GavelContextImplementation) SetupAgent(f *w_go.FeedbackStyle, force bool) error {

	// If we're not forcing, and agent exists, we just print it out and move on.
	if !force {
		version, err := ctx.agent.Version()
		if err == nil {
			f.Printf("%v Agent '%s' already exists, and the version version is: %s\n", f.Emoji(w_go.EmojiMagnifierRight), ctx.agent.Name(), version)
			return nil
		}
	}

	err := ctx.agent.Setup(f)
	if err != nil {
		return err
	}
	version, err := ctx.agent.Version()
	if err == nil {
		f.Printf("%v Agent '%s' was setup, and the version version is: %s\n", f.Emoji(w_go.EmojiMagnifierRight), ctx.agent.Name(), version)
		return nil
	} else {
		return fmt.Errorf("Setup executed, but version could not be determined: %v", err)
	}
}

func (ctx *GavelContextImplementation) AddResult(test AiTest, grade GavelGrade) {
	ctx.sumScores += grade.Score
	ctx.numTests++
}

func (ctx *GavelContextImplementation) ReportErrorResult(test AiTest, err error) {
	ctx.numTests++
	ctx.errors = append(ctx.errors, fmt.Sprintf("Test %s: %s", test.Label(), err.Error()))
}

func (ctx *GavelContextImplementation) Version() (string, error) {
	ver, err := ctx.agent.Version()
	if err != nil {
		return ver, err
	}
	return ctx.agent.Name() + " version: " + ver, nil
}

func (ctx *GavelContextImplementation) RunTaskInADirectory(task string, directory string, f *w_go.FeedbackStyle) (string, error) {
	f.Printf("%v Sending a task to agent '%s' in directory '%s':\n%s\n", f.Emoji(w_go.EmojiPointRight), ctx.agent.Name(), directory, f.FormatAiContent(task, false))

	answer, err := ctx.agent.RunTaskInADirectory(task, directory, f)
	if err != nil {
		return answer, err
	}
	f.Printf("%v Received an answer from agent '%s':\n%s\n", f.Emoji(w_go.EmojiPointLeft), ctx.agent.Name(), f.FormatAiContent(answer, true))
	return answer, nil
}

func (ctx *GavelContextImplementation) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	f.Printf("%v Sending a question to agent '%s':\n%s\n", f.Emoji(w_go.EmojiPointRight), ctx.agent.Name(), f.FormatAiContent(prompt, false))

	answer, err := ctx.agent.AskQuestion(prompt, f)
	if err != nil {
		return answer, err
	}
	f.Printf("%v Received an answer from agent '%s':\n%s\n", f.Emoji(w_go.EmojiPointLeft), ctx.agent.Name(), f.FormatAiContent(answer, true))
	return answer, nil
}

func (ctx *GavelContextImplementation) AverageScore() float64 {
	if ctx.numTests == 0 {
		return 0.0
	}
	return float64(ctx.sumScores) / float64(ctx.numTests)
}

func (ctx *GavelContextImplementation) Agent() agent.ActiveAgent {
	return ctx.agent
}

func (ctx *GavelContextImplementation) NumTests() int {
	return ctx.numTests
}

func (ctx *GavelContextImplementation) Errors() []string {
	return ctx.errors
}

func CreateGavelContext(agentName string) (GavelContext, error) {
	agent, err := agent.ActivateAgent(agentName)
	if err != nil {
		return nil, err
	}
	return &GavelContextImplementation{
		agent: agent,
	}, nil
}

// JSON loader for the suite
func LoadSuite(filename string) (Suite, error) {
	buf, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var suite RawJsonSuite
	suite.Root = filepath.Dir(filename)
	err = json.Unmarshal(buf, &suite)
	if err != nil {
		return nil, err
	}

	return &suite, nil
}

func RunSuiteFromFilename(context GavelContext, filename string, f *w_go.FeedbackStyle) error {
	f.Printf("%v Loading suite from %s\n", f.Emoji(w_go.EmojiBook), filename)
	suite, err := LoadSuite(filename)
	if err != nil {
		return err
	}
	if suite.SuiteId() != "" {
		f.Printf("%v Suite ID: %s\n", f.Emoji(w_go.EmojiBook), suite.SuiteId())
	}
	if suite.SuiteDescription() != "" {
		f.Printf("%v Description: %s\n", f.Emoji(w_go.EmojiBook), suite.SuiteDescription())
	}
	for i, test := range suite.Tests() {
		fmt.Printf("%v Running test %d of %d\n", f.Emoji(w_go.EmojiMagnifierRight), i+1, suite.TestCount())
		result, err := test.Run(context, f)
		if err != nil {
			// Somethign was wrong
			context.ReportErrorResult(test, err)
		} else {
			context.AddResult(test, result.Grade())
		}
	}

	f.PrintfAnyway("%v Suite completed. Average Score: %.2f over %d tests.\n", f.Emoji(w_go.EmojiTrophy), context.AverageScore(), context.NumTests())
	if len(context.Errors()) > 0 {
		f.PrintfAnyway("%v %d Errors occurred during the suite execution:\n", f.Emoji(w_go.EmojiFail), len(context.Errors()))
		for _, err := range context.Errors() {
			f.PrintfAnyway("  %v %s\n", f.Emoji(w_go.EmojiSubtree), err)
		}
	}
	return nil
}
