/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/gavel/validation"

	"github.com/spf13/cobra"
)

var agentVersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Shows the version of the agent",
	Long:  `Running this command will show the version of the agent.`,
	Run: func(cmd *cobra.Command, args []string) {
		context, err := validation.CreateGavelContext(agent)
		cobra.CheckErr(err)
		version, err := context.Version()
		cobra.CheckErr(err)
		fmt.Println(version)
	},
}

func init() {
	agentCmd.AddCommand(agentVersionCmd)
}
