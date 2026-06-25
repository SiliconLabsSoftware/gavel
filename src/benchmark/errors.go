/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
)

func formatError(err error) string {
	if err == nil {
		return "<nil>"
	}
	if msg := strings.TrimSpace(err.Error()); msg != "" {
		return msg
	}
	return fmt.Sprintf("%T", err)
}

func formatBenchmarkError(label string, err error) string {
	if label == "" {
		label = "(unlabeled)"
	}
	return fmt.Sprintf("Test %s: %s", label, formatError(err))
}

const maxAgentOutputLen = 16000

func truncateAgentOutput(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func enrichAgentError(err error, answer ai_agent.AgentResponse) error {
	if err == nil {
		return nil
	}
	msg := formatError(err)
	if answer != nil {
		if out := strings.TrimSpace(answer.Response()); out != "" {
			msg += "; agent output: " + truncateAgentOutput(out, maxAgentOutputLen)
		}
	}
	return fmt.Errorf("%s", msg)
}
