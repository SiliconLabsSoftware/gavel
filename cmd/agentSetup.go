// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"github.com/SiliconLabsSoftware/gavel/benchmark"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

// agentSetupCmd represents the agentSetup command
var agentSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Sets up the specific agent",
	Long:  `This executes an agent specific setup, whatever that means for each agent.`,
	Run: func(cmd *cobra.Command, args []string) {
		isAll, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)
		isForce, err := cmd.Flags().GetBool(ArgForce)
		cobra.CheckErr(err)
		if isAll {
			for _, name := range ai_agent.AllEnabledAgents() {
				fmt.Printf("%v Setting up agent: %s\n", _e(w_go.EmojiRocket), name)
				ctx, err := benchmark.CreateGavelContext(name, 0)
				cobra.CheckErr(err)
				err = ctx.SetupAgent(_f(), isForce)
				cobra.CheckErr(err)
			}
		} else {
			ctx, err := benchmark.CreateGavelContext(selectedAgent, 0)
			cobra.CheckErr(err)
			err = ctx.SetupAgent(_f(), isForce)
			cobra.CheckErr(err)
		}
	},
}

func init() {
	agentCmd.AddCommand(agentSetupCmd)
	agentSetupCmd.Flags().Bool(ArgForce, false, "Force the setup of the agent")
}
