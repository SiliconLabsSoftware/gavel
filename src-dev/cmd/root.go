/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gavel-dev",
	Short: "Development-time interface.",
	Long:  `This is the development and CI script to drive the execution and CI of the main application.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("verbose", "v", false, "Enable verbose operation")
}
