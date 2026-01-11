/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/gavel/agent"

	"github.com/spf13/cobra"
)

const ArgQuestion = "question"

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Simple prompot through the agent",
	Long:  `This method will create a default agent and then use it for a prompt. It prints out the answer.`,
	Run: func(cmd *cobra.Command, args []string) {
		q, err := cmd.Flags().GetString(ArgQuestion)

		agent, err := agent.CreateDefaultAgent()
		cobra.CheckErr(err)
		answer, err := agent.AskQuestion(q, _f())
		cobra.CheckErr(err)
		fmt.Println(answer)
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().StringP(ArgQuestion, "q", "", "Question asked to the agent.")
	askCmd.MarkFlagRequired(ArgQuestion)
}
