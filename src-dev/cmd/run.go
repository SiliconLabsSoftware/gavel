/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"silabs/gavel/gavel-dev/dev"

	"github.com/spf13/cobra"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Builds and runs gavel program.",
	Long:  `Useful shortcut to execute gavel via the dev script.`,
	Run: func(cmd *cobra.Command, args []string) {
		_, err := dev.RunGavel()
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
