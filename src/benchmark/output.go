/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/

package benchmark

import (
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// shouldStreamAgentOutput mirrors ai_agent.ShouldStreamAgentOutput: live CLI output when not quiet.
func shouldStreamAgentOutput(f *w_go.FeedbackStyle) bool {
	return f != nil && !f.Quiet
}

// printFormattedAgentResponseIfBuffered prints a formatted agent response only when the CLI
// did not already stream subprocess output to the terminal.
func printFormattedAgentResponseIfBuffered(f *w_go.FeedbackStyle, emoji w_go.EmojiType, label string, response string) {
	if shouldStreamAgentOutput(f) {
		return
	}
	f.Printf("%v %s\n%s\n", f.Emoji(emoji), label, f.FormatAiContent(response, true))
}
