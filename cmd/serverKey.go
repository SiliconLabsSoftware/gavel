// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var serverKeyCmd = &cobra.Command{
	Use:   "key",
	Short: "Displays key info on a given server",
	Long:  `Queries information about the key you are using.`,
	Run: func(cmd *cobra.Command, args []string) {
		cobra.CheckErr(getServerContext(cmd).PrintServerKeyInfo())
	},
}

func init() {
	serverCmd.AddCommand(serverKeyCmd)
}
