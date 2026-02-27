/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/gavel/agent"
	"silabs/wing/w_go"

	"github.com/spf13/cobra"
)

var mcpListCmd = &cobra.Command{
	Use:   "list",
	Short: "List MCP servers for the selected agent",
	Long:  `Lists MCP servers configured for the selected agent (e.g. from ~/.cursor/mcp.json for Cursor).`,
	Run: func(cmd *cobra.Command, args []string) {
		active, err := agent.ActivateAgent(selectedAgent)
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
			if s.Type == agent.HTTP && s.Url != "" {
				fmt.Printf("    %v url: %s\n", _e(w_go.EmojiSubtree), s.Url)
			}
			if s.Type == agent.STDIN && s.Command != "" {
				fmt.Printf("    %v command: %s\n", _e(w_go.EmojiSubtree), s.Command)
			}
			if s.ApiToken != "" {
				masked := s.ApiToken[:4] + "..." + s.ApiToken[len(s.ApiToken)-4:]
				fmt.Printf("    %v api-token: %s\n", _e(w_go.EmojiSubtree), masked)
			}
		}
	},
}

func init() {
	mcpCmd.AddCommand(mcpListCmd)
}
