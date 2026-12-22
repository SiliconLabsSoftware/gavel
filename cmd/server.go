// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Access server-related information",
	Long:  `Using subcommands under this, allows you to access certain server-based information.`,
}

func init() {
	rootCmd.AddCommand(serverCmd)
	registerLlmContextPersistentFlags(serverCmd)
}
