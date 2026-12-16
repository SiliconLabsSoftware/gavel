// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var sltDefaultsCmd = &cobra.Command{
	Use:   "defaults",
	Short: "Prints the slt_default.ini content for an update site.",
	Long:  `Prints the content of slt_default.ini as produced for a given SLT update site.`,
	Run: func(cmd *cobra.Command, args []string) {
		sltUpdateSiteToUse, err := sltUpdateSiteFromCmd(cmd)
		cobra.CheckErr(err)
		fmt.Print(sltUpdateSiteToUse.SltDefaultIniContent())
	},
}

func init() {
	sltCmd.AddCommand(sltDefaultsCmd)
	addSltSiteFlag(sltDefaultsCmd)
}
