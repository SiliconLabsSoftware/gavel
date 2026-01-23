/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"silabs/gavel/agent"

	"github.com/spf13/cobra"
)

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agents.",
	Long:  `Lists all the agents that integrate with gavel.`,
	Run: func(cmd *cobra.Command, args []string) {
		for _, name := range agent.AllAvailableAgents() {
			a := agent.Agent(name)
			fmt.Printf("%s (enabled: %v)\n", name, a.IsEnabled)
		}
	},
}

func init() {
	agentCmd.AddCommand(agentListCmd)
}
