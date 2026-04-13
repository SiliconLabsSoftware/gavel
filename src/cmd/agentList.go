/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agents.",
	Long:  `Lists all the agents that integrate with gavel.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("%v Available agents:\n", _e(w_go.EmojiMagnifierRight))
		for _, name := range ai_agent.AllAvailableAgents() {
			a := ai_agent.Agent(name)
			var state string
			if a.IsEnabled {
				state = "enabled"
			} else {
				state = "disabled"
			}
			fmt.Printf("  %v %s\n", _e(w_go.EmojiSubtree), name)
			fmt.Printf("    %v Enablement state: %s\n", _e(w_go.EmojiPointRight), state)
			fmt.Printf("    %v Documentation: %s\n", _e(w_go.EmojiGlobe), a.Url)
			fmt.Printf("    %v Local binary to run: %s\n", _e(w_go.EmojiRocket), a.Binary)
		}
	},
}

func init() {
	agentCmd.AddCommand(agentListCmd)
}
