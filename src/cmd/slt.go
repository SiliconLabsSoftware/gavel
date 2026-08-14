/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/SiliconLabsSoftware/util-go/w_pkg"

	"github.com/spf13/cobra"
)

// sltCmd represents the slt command
var sltCmd = &cobra.Command{
	Use:   "slt",
	Short: "Various SLT commands.",
	Long:  `Use these commands to interact with the SLT.`,
}

func sltUpdateSiteFromCmd(cmd *cobra.Command) (w_pkg.SltUpdateSite, error) {
	siteAlias, err := cmd.Flags().GetString(ArgSite)
	if err != nil {
		return w_pkg.SltUpdateSite{}, err
	}
	return w_pkg.GetUpdateSite(siteAlias), nil
}

func addSltSiteFlag(cmd *cobra.Command) {
	cmd.Flags().String(ArgSite, "internal/ai-tools-beta2", "SLT update site alias (e.g. ai, daily, unstable, or a custom path).")
}

func init() {
	rootCmd.AddCommand(sltCmd)
}
