/*
Copyright © 2026 Silicon Labs
Author: timotej.ecimovic@silabs.com
*/

package agent

type Agent interface {
	Name() string
	AskQuestion(prompt string) (string, error)
}

func CreateDefaultAgent() (Agent, error) {
	return CreateCursorAgent(), nil
}
