/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/spf13/cobra"
)

var mcpCmd = &cobra.Command{
	Use:   "mcp",
	Short: "MCP (Model Context Protocol) server commands",
	Long:  `Commands for listing and inspecting MCP servers configured for the selected agent.`,
}

func init() {
	rootCmd.AddCommand(mcpCmd)
}
