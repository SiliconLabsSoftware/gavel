// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

// agentCmd represents the agent command
var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Various agent commands",
	Long:  `Commands in this category execute various agent commands.`,
}

func init() {
	rootCmd.AddCommand(agentCmd)
	agentCmd.PersistentFlags().Bool(ArgAll, false, "Use all agents when applicable.")
}
