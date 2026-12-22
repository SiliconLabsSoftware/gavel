// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var serverModelsInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "More information about models",
	Long:  `Using a /model/info call, provide more information about models.`,
	Run: func(cmd *cobra.Command, args []string) {
		cobra.CheckErr(getServerContext(cmd).PrintServerModelInfo())
	},
}

func init() {
	serverModelsCmd.AddCommand(serverModelsInfoCmd)
}
