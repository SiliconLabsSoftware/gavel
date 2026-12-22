// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "selfcheck",
	Short: "Runs the gavel self-check.",
	Long:  `Self-check runs the basic consistency checks.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := w_dev.RunGoProgramFromSourceDirectory(appSourceDir, "selfcheck")
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
}
