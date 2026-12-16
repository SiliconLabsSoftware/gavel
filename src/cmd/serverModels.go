// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var serverModelsCmd = &cobra.Command{
	Use:   "models",
	Short: "List all models on a server",
	Long:  `Use this command to list all available models on a given server.`,
	Run: func(cmd *cobra.Command, args []string) {
		cobra.CheckErr(getServerContext(cmd).PrintServerModelList())
	},
}

func init() {
	serverCmd.AddCommand(serverModelsCmd)
}
