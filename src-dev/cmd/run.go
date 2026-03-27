/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Builds and runs gavel program.",
	Long:  `Useful shortcut to execute gavel via the dev script.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := w_dev.BuildAndRunGoProgramFromSourceDirectory("gavel", "../src", GavelVersion(), "../dist", args...)
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
