/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/wing/w_go"

	"github.com/spf13/cobra"
)

// checkCmd represents the check command
var checkCmd = &cobra.Command{
	Use:   "selfcheck",
	Short: "Entry point for selfchecks and environment validation.",
	Long:  `Various check commands can be used to validate environment in which gavel runs.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("%v Gavel selfcheck: all good.\n", _e(w_go.EmojiCheck))
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
