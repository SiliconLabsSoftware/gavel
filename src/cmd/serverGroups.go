// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var serverModelGroupsCmd = &cobra.Command{
	Use:   "groups",
	Short: "List model groups",
	Long:  `Get information about model groups.`,
	Run: func(cmd *cobra.Command, args []string) {
		cobra.CheckErr(getServerContext(cmd).PrintServerModelGroups())
	},
}

func init() {
	serverCmd.AddCommand(serverModelGroupsCmd)
}
