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

var agentVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Shows the version of the agent",
	Long:  `Running this command will show the version of the agent.`,
	Run: func(cmd *cobra.Command, args []string) {
		isAll, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)
		if isAll {
			fmt.Printf("%v Agent versions:\n", _e(w_go.EmojiMagnifierRight))
			for _, name := range ai_agent.AllEnabledAgents() {
				ctx, err := benchmark.CreateGavelContext(name, 0)
				cobra.CheckErr(err)
				version, err := ctx.Version()
				cobra.CheckErr(err)
				fmt.Printf("%v '%s': %s\n", _e(w_go.EmojiSubtree), name, version)
			}
		} else {
			ctx, err := benchmark.CreateGavelContext(selectedAgent, 0)
			cobra.CheckErr(err)
			version, err := ctx.Version()
			cobra.CheckErr(err)
			fmt.Println(version)
		}
	},
}

func init() {
	agentCmd.AddCommand(agentVersionCmd)
}
