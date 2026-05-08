/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/spf13/cobra"
)

var serverModelsInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "More information about models",
	Long:  `Using a /model/info call, provide more information about models.`,
	Run: func(cmd *cobra.Command, args []string) {
		serverPrintModelInfo(getServerContext(cmd))
	},
}

func init() {
	serverModelsCmd.AddCommand(serverModelsInfoCmd)
}
