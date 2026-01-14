/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"silabs/gavel/agent"
	"silabs/gavel/validation"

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
			for _, name := range agent.AllAgents() {
				ctx, err := validation.CreateGavelContext(name)
				cobra.CheckErr(err)
				err = ctx.SetupAgent(_f(), isForce)
				cobra.CheckErr(err)
			}
		} else {
			ctx, err := validation.CreateGavelContext(selectedAgent)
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
