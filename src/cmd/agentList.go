/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"silabs/gavel/agent"
	"silabs/wing/w_go"

	"github.com/spf13/cobra"
)

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agents.",
	Long:  `Lists all the agents that integrate with gavel.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("%v Available agents:\n", _e(w_go.EmojiMagnifierRight))
		for _, name := range agent.AllAvailableAgents() {
			a := agent.Agent(name)
			fmt.Printf("  %v %s (enabled: %v)\n", _e(w_go.EmojiSubtree), name, a.IsEnabled)
		}
	},
}

func init() {
	agentCmd.AddCommand(agentListCmd)
}
