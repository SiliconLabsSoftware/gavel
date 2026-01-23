/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"silabs/gavel/agent"
	"silabs/wing/w_go"
)

type GavelContext struct {
	agent     agent.ActiveAgent
	errors    []string
	sumScores int
	numTests  int
}

func (ctx *GavelContext) SetupAgent(f *w_go.FeedbackStyle, force bool) error {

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

func (ctx *GavelContext) AddResult(test *QAndATest, score int) {
	ctx.sumScores += score
	ctx.numTests++
}

func (ctx *GavelContext) ReportErrorResult(test *QAndATest, err error) {
	ctx.numTests++
	ctx.errors = append(ctx.errors, fmt.Sprintf("Test %s: %s", test.Label, err.Error()))
}

func (ctx *GavelContext) Version() (string, error) {
	ver, err := ctx.agent.Version()
	if err != nil {
		return "", err
	}
	return ctx.agent.Name() + " version: " + ver, nil
}

func (ctx *GavelContext) AskQuestion(prompt string, f *w_go.FeedbackStyle) (string, error) {
	f.Printf("%v Sending a question to agent '%s':\n%s\n", f.Emoji(w_go.EmojiPointRight), ctx.agent.Name(), f.FormatAiContent(prompt, false))

	answer, err := ctx.agent.AskQuestion(prompt, f)
	if err != nil {
		return "", err
	}
	f.Printf("%v Received an answer from agent '%s':\n%s\n", f.Emoji(w_go.EmojiPointLeft), ctx.agent.Name(), f.FormatAiContent(answer, true))
	return answer, nil
}

func (ctx *GavelContext) AverageScore() float64 {
	if ctx.numTests == 0 {
		return 0.0
	}
	return float64(ctx.sumScores) / float64(ctx.numTests)
}

type QAndATest struct {
	Label    string `json:"label"`
	Question string `json:"question"`
	Expected string `json:"expected"`
}

type Suite struct {
	QAndA []*QAndATest `json:"q-and-a"`
}

func CreateGavelContext(agentName string) (*GavelContext, error) {
	agent, err := agent.ActivateAgent(agentName)
	if err != nil {
		return nil, err
	}
	return &GavelContext{
		agent: agent,
	}, nil
}

// JSON loader for the suite
func LoadSuite(filename string) (*Suite, error) {
	buf, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var suite Suite
	err = json.Unmarshal(buf, &suite)
	if err != nil {
		return nil, err
	}
	return &suite, nil
}

func RunSuiteFromFilename(context *GavelContext, filename string, f *w_go.FeedbackStyle) error {
	f.Printf("%v Loading suite from %s\n", f.Emoji(w_go.EmojiBook), filename)
	suite, err := LoadSuite(filename)
	if err != nil {
		return err
	}
	for i, test := range suite.QAndA {
		fmt.Printf("%v Running test %d of %d\n", f.Emoji(w_go.EmojiMagnifierRight), i+1, len(suite.QAndA))
		answer, err := context.AskQuestion(test.Question, f)
		if err != nil {
			return err
		}
		err = ScoreResult(context, test, answer, f)
		if err != nil {
			// Somethign was wrong
			context.ReportErrorResult(test, err)
		}
	}

	f.PrintfAnyway("%v Suite completed. Average Score: %.2f over %d tests.\n", f.Emoji(w_go.EmojiTrophy), context.AverageScore(), context.numTests)
	if len(context.errors) > 0 {
		f.PrintfAnyway("%v %d Errors occurred during the suite execution:\n", f.Emoji(w_go.EmojiFail), len(context.errors))
		for _, err := range context.errors {
			f.PrintfAnyway("  %v %s\n", f.Emoji(w_go.EmojiSubtree), err)
		}
	}
	return nil
}
