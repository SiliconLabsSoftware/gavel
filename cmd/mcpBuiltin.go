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

var mcpBuiltinCmd = &cobra.Command{
	Use:   "built-in",
	Short: "List well-known MCP servers shipped with Gavel",
	Long:  `Prints the hardcoded catalog of suggested MCP servers (ai_agent.WellKnownMcpServers). These are not read from agent config.`,
	Run: func(cmd *cobra.Command, args []string) {
		servers := ai_agent.WellKnownMcpServers
		if len(servers) == 0 {
			fmt.Printf("%v No built-in MCP servers are defined.\n", _e(w_go.EmojiMagnifierRight))
			return
		}
		fmt.Printf("%v Built-in (well-known) MCP servers:\n", _e(w_go.EmojiMagnifierRight))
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
	mcpCmd.AddCommand(mcpBuiltinCmd)
}
