// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

// slcCmd represents the slc command
var slcCmd = &cobra.Command{
	Use:   "slc",
	Short: "Toplevel command for running various slc operations.",
	Long:  `Toplevel command for running various slc operations.`,
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(slcCmd)
}
