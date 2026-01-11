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
	Agent     agent.Agent
	SumScores int
	NumTests  int
}

func (ctx *GavelContext) AddResult(test *QAndATest, score int) {
	ctx.SumScores += score
	ctx.NumTests++
}

func (ctx *GavelContext) AverageScore() float64 {
	if ctx.NumTests == 0 {
		return 0.0
	}
	return float64(ctx.SumScores) / float64(ctx.NumTests)
}

type QAndATest struct {
	Question string `json:"question"`
	Expected string `json:"expected"`
}

type Suite struct {
	QAndA []*QAndATest `json:"q-and-a"`
}

func CreateGavelContext() (*GavelContext, error) {
	agent, err := agent.CreateDefaultAgent()
	if err != nil {
		return nil, err
	}
	return &GavelContext{
		Agent: agent,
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
		answer, err := context.Agent.AskQuestion(test.Question, f)
		if err != nil {
			return err
		}
		ScoreResult(context, test, answer, f)
	}

	f.PrintfAnyway("%v Suite completed. Average Score: %.2f over %d tests.\n", f.Emoji(w_go.EmojiTrophy), context.AverageScore(), context.NumTests)
	return nil
}
