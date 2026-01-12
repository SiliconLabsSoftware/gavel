/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"silabs/wing/w_dev"

	"github.com/spf13/cobra"
)

var sltInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Installs the SLT.",
	Long:  `Downloads slt from artifactory and installs it to ~/.silabs/.slt/`,
	Run: func(cmd *cobra.Command, args []string) {
		var ctx *w_dev.SltContext
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			cobra.CheckErr(err)
		}
		ctx, err = w_dev.SltLocate()
		if err != nil {
			cobra.CheckErr(err)
		}

		if ctx != nil && !force {
			fmt.Printf("Slt is already installed at: %s\n", ctx.BinaryLocation())
		} else {
			ctx, err = w_dev.SltInstall()
			cobra.CheckErr(err)
			fmt.Printf("Slt installed to: %s\n", ctx.BinaryLocation())
		}

		sltVersion, err := ctx.RunAndPrintVersion()
		if err != nil {
			cobra.CheckErr(err)
		}
		fmt.Printf("%s\n", sltVersion)
	},
}

func init() {
	sltCmd.AddCommand(sltInstallCmd)
	sltInstallCmd.Flags().BoolP("force", "f", false, "Force installation even if SLT is already installed.")
}
