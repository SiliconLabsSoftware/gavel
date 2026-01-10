package validation

import (
	"encoding/json"
	"fmt"
	"os"
	"silabs/gavel/agent"
)

type GavelContext struct {
	Agent agent.Agent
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

func RunSuiteFromFilename(context *GavelContext, filename string) error {
	suite, err := LoadSuite(filename)
	if err != nil {
		return err
	}
	for _, test := range suite.QAndA {
		answer, err := context.Agent.AskQuestion(test.Question)
		if err != nil {
			return err
		}
		fmt.Printf("Expected answer: %s\n", test.Expected)
		fmt.Printf("Received answer: %s\n", answer)
	}
	return nil
}
