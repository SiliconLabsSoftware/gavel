/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var sltSiteCmd = &cobra.Command{
	Use:   "site",
	Short: "Prints the SLT update site path in use.",
	Long:  `Prints the Path of the SLT update site that would be used by default (or the one selected via --site). If the Alias differs from the Path, the Alias is printed as well.`,
	Run: func(cmd *cobra.Command, args []string) {
		sltUpdateSiteToUse, err := sltUpdateSiteFromCmd(cmd)
		cobra.CheckErr(err)
		fmt.Println(sltUpdateSiteToUse.Path)
		if sltUpdateSiteToUse.Alias != sltUpdateSiteToUse.Path {
			fmt.Printf("Alias: %s\n", sltUpdateSiteToUse.Alias)
		}
	},
}

func init() {
	sltCmd.AddCommand(sltSiteCmd)
	addSltSiteFlag(sltSiteCmd)
}
