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
	agent     agent.Agent
	sumScores int
	numTests  int
}

func (ctx *GavelContext) AddResult(test *QAndATest, score int) {
	ctx.sumScores += score
	ctx.numTests++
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
	Question string `json:"question"`
	Expected string `json:"expected"`
}

type Suite struct {
	QAndA []*QAndATest `json:"q-and-a"`
}

func CreateGavelContext(agentName string) (*GavelContext, error) {
	agent, err := agent.CreateAgent(agentName)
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
		ScoreResult(context, test, answer, f)
	}

	f.PrintfAnyway("%v Suite completed. Average Score: %.2f over %d tests.\n", f.Emoji(w_go.EmojiTrophy), context.AverageScore(), context.numTests)
	return nil
}
