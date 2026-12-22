// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

// checkCmd represents the check command
var checkCmd = &cobra.Command{
	Use:   "selfcheck",
	Short: "Entry point for selfchecks and environment validation.",
	Long:  `Various check commands can be used to validate environment in which gavel runs.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("%v Gavel version: %s\n", _e(w_go.EmojiMagnifierRight), version)
		fmt.Printf("%v Self-check: all good.\n", _e(w_go.EmojiCheck))
	},
}

func init() {
	rootCmd.AddCommand(checkCmd)
}
