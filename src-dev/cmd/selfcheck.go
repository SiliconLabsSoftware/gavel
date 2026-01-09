/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"silabs/gavel/gavel-dev/dev"

	"github.com/spf13/cobra"
)

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "selfcheck",
	Short: "Runs the gavel self-check.",
	Long:  `Self-check runs the basic consistency checks.`,
	Run: func(cmd *cobra.Command, args []string) {
		_, err := dev.SelfcheckGavel()
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}
