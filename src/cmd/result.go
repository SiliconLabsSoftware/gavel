/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/spf13/cobra"
)

var resultCmd = &cobra.Command{
	Use:   "result",
	Short: "Commands for working with Gavel result JSON files",
	Long:  `Subcommands list or upload suite result files produced by test runs.`,
}

func init() {
	rootCmd.AddCommand(resultCmd)
}
