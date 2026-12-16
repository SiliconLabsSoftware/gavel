// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"github.com/SiliconLabsSoftware/gavel/benchmark"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/spf13/cobra"
)

var askContinueSession bool
var askSessionID string
var askNoStats bool

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Simple prompt through the agent",
	Long: `Send a single prompt to the configured agent and print the response.

Optional session control:
  --continue-session   Ask the agent backend to continue the previous session when supported.
  --session <id>       Resume or attach to a specific session id when supported (see agent CLI docs).
  --no-stats           Do not print agent statistics after the response.`,
	Run: func(cmd *cobra.Command, args []string) {
		q, err := cmd.Flags().GetString(ArgPrompt)
		cobra.CheckErr(err)

		context, err := benchmark.CreateGavelContext(selectedAgent, agentTimeout())
		cobra.CheckErr(err)

		fb := _f()
		// Run the agent quietly so ask can print the answer once, then optional statistics.
		runFb := &w_go.FeedbackStyle{Quiet: true, NoEmoji: fb.NoEmoji}
		opts := ai_agent.NewPromptOptions("", askContinueSession, askSessionID, runFb)
		if !fb.Quiet {
			fmt.Printf("%v Sending a prompt to agent '%s'\n", _e(w_go.EmojiPointRight), selectedAgent)
		}

		answer, err := context.Prompt(q, opts)
		cobra.CheckErr(err)
		fmt.Println(answer.Response())
		if !askNoStats {
			printAskStatistics(answer.Statistics())
		}
	},
}

func printAskStatistics(stats ai_agent.AgentStatistics) {
	if stats == nil {
		return
	}
	fmt.Println("---")
	fmt.Printf("%v Duration: %s\n", _e(w_go.EmojiClock), stats.Duration())
	fmt.Printf("%v Input tokens: %d\n", _e(w_go.EmojiSubtree), stats.InputTokens())
	fmt.Printf("%v Output tokens: %d\n", _e(w_go.EmojiSubtree), stats.OutputTokens())
	fmt.Printf("%v Cache read tokens: %d\n", _e(w_go.EmojiSubtree), stats.CacheReadTokens())
	fmt.Printf("%v Cache write tokens: %d\n", _e(w_go.EmojiSubtree), stats.CacheWriteTokens())
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().String(ArgPrompt, "", "Prompt sent to the agent.")
	askCmd.Flags().BoolVar(&askContinueSession, ArgContinueSession, false, "Continue the agent's previous session when the backend supports it.")
	askCmd.Flags().StringVar(&askSessionID, ArgSession, "", "Explicit backend session id to resume or attach to when supported.")
	askCmd.Flags().BoolVar(&askNoStats, ArgNoStats, false, "Do not print agent statistics after the response.")
	askCmd.MarkFlagRequired(ArgPrompt)
}
