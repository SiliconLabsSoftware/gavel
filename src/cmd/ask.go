/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/gavel/validation"

	"github.com/spf13/cobra"
)

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask",
	Short: "Simple prompot through the agent",
	Long:  `This method will create a default agent and then use it for a prompt. It prints out the answer.`,
	Run: func(cmd *cobra.Command, args []string) {
		q, err := cmd.Flags().GetString(ArgQuestion)

		context, err := validation.CreateGavelContext(selectedAgent)
		cobra.CheckErr(err)
		answer, err := context.AskQuestion(q, _f())
		cobra.CheckErr(err)
		fmt.Println(answer)
	},
}

func init() {
	rootCmd.AddCommand(askCmd)
	askCmd.Flags().String(ArgQuestion, "", "Question asked to the agent.")
	askCmd.MarkFlagRequired(ArgQuestion)
}
