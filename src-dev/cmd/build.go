/*
Copyright © 2024 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"silabs/gavel/gavel-dev/dev"

	"github.com/spf13/cobra"
)

// buildCmd represents the build command
var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Builds gavel",
	Long:  `Executes the building of the whole repo.`,
	Run: func(cmd *cobra.Command, args []string) {
		_, err := dev.BuildGavel()
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
