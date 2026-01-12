/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// sltCmd represents the slt command
var sltCmd = &cobra.Command{
	Use:   "slt",
	Short: "Various SLT commands.",
	Long:  `Use these commands to interact with the SLT.`,
}

func init() {
	rootCmd.AddCommand(sltCmd)
}
