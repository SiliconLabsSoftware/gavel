// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var mcpListCmd = &cobra.Command{
	Use:   "list",
	Short: "List MCP servers for the selected agent",
	Long:  `Lists MCP servers configured for the selected agent (e.g. from ~/.cursor/mcp.json for Cursor).`,
	Run: func(cmd *cobra.Command, args []string) {
		active, err := ai_agent.ActivateAgent(selectedAgent)
		cobra.CheckErr(err)
		servers, err := active.ListMcpServers()
		cobra.CheckErr(err)
		if len(servers) == 0 {
			fmt.Printf("%v No MCP servers configured for %s.\n", _e(w_go.EmojiMagnifierRight), selectedAgent)
			return
		}
		fmt.Printf("%v MCP servers for %s:\n", _e(w_go.EmojiMagnifierRight), selectedAgent)
		for _, s := range servers {
			fmt.Printf("  %v %s\n", _e(w_go.EmojiPointRight), s.Name)
			fmt.Printf("    %v type: %s\n", _e(w_go.EmojiSubtree), s.Type)
			if s.Type == ai_agent.HTTP && s.Url != "" {
				fmt.Printf("    %v url: %s\n", _e(w_go.EmojiSubtree), s.Url)
			}
			if s.Type == ai_agent.STDIN && s.Command != "" {
				fmt.Printf("    %v command: %s\n", _e(w_go.EmojiSubtree), s.Command)
			}
			for _, h := range s.HttpHeaders {
				fmt.Printf("    %v header: %s: %s\n", _e(w_go.EmojiSubtree), h.HeaderName, h.HeaderContent)
			}
		}
	},
}

func init() {
	mcpCmd.AddCommand(mcpListCmd)
}
