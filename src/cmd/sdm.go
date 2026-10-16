/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// sdmCmd represents the sdm command group.
var sdmCmd = &cobra.Command{
	Use:   "sdm",
	Short: "Commands to interact with Simplicity Device Manager.",
	Long:  `Use these commands to query and control the Simplicity Device Manager (SDM) server.`,
}

func init() {
	rootCmd.AddCommand(sdmCmd)
}
