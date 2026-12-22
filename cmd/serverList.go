// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/spf13/cobra"
)

var serverListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available servers",
	Long:  `Prints out all the servers and aliases.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Following is a list of all available servers. You can use them via --server argument, using either name or alias. First in the list is the default.\n\n")
		ai_llm.PrintServers()
	},
}

func init() {
	serverCmd.AddCommand(serverListCmd)
}
