// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP (Model Context Protocol) server commands",
	Long:  `Commands for listing and inspecting MCP servers: agent config (list, add) and the built-in well-known catalog (built-in).`,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}
