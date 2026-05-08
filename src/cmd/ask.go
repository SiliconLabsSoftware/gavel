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

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Simple prompt through the agent",
	Long:  `This method will create a default agent and then use it for a prompt. It prints out the answer.`,
	Run: func(cmd *cobra.Command, args []string) {
		q, err := cmd.Flags().GetString(ArgPrompt)

		context, err := benchmark.CreateGavelContext(selectedAgent)
		cobra.CheckErr(err)
		answer, err := context.Prompt(q, ai_agent.PromptOpts(_f()))
		fmt.Println(answer)
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().String(ArgPrompt, "", "Prompt sent to the agent.")
	askCmd.MarkFlagRequired(ArgPrompt)
}
