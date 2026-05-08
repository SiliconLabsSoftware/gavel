/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
)

var rawAskCmd = &cobra.Command{
	Use:   "ask",
	Short: "Ask a simple question",
	Long:  `Takes a question and asks it.`,
	Run: func(cmd *cobra.Command, args []string) {
		sc := getServerContext(cmd)
		q, err := cmd.Flags().GetString("question")
		cobra.CheckErr(err)

		answer, err := rawAskCompletion(sc, q)
		cobra.CheckErr(err)
		ai_util.PrintResponse(sc, answer, false)
	},
}

func init() {
	rawCmd.AddCommand(rawAskCmd)
	rawAskCmd.Flags().String("question", "", "Specify a question to ask.")
	rawAskCmd.MarkFlagRequired("question")
}
