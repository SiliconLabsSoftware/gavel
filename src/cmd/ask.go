/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/gavel/benchmark"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/spf13/cobra"
)

var askContinueSession bool
var askSessionID string

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Simple prompt through the agent",
	Long: `Send a single prompt to the configured agent and print the response.

Optional session control:
  --continue-session   Ask the agent backend to continue the previous session when supported.
  --session <id>       Resume or attach to a specific session id when supported (see agent CLI docs).`,
	Run: func(cmd *cobra.Command, args []string) {
		q, err := cmd.Flags().GetString(ArgPrompt)
		cobra.CheckErr(err)

		context, err := benchmark.CreateGavelContext(selectedAgent, agentTimeout())
		cobra.CheckErr(err)

		fb := _f()
		opts := ai_agent.NewPromptOptions("", askContinueSession, askSessionID, fb)
		answer, err := context.Prompt(q, opts)
		cobra.CheckErr(err)
		if fb.Quiet {
			fmt.Println(answer.Response())
		}
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().String(ArgPrompt, "", "Prompt sent to the agent.")
	askCmd.Flags().BoolVar(&askContinueSession, ArgContinueSession, false, "Continue the agent's previous session when the backend supports it.")
	askCmd.Flags().StringVar(&askSessionID, ArgSession, "", "Explicit backend session id to resume or attach to when supported.")
	askCmd.MarkFlagRequired(ArgPrompt)
}
