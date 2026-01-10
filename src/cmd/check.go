/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// checkCmd represents the check command
var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Entry point for selfchecks and environment validation.",
	Long:  `Various check commands can be used to validate environment in which gavel runs.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("All good.")
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
