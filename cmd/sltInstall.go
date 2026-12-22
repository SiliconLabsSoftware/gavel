// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var sltInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Installs the SLT binary.",
	Long:  `Downloads SLT from artifactory and installs it to ~/.silabs/.slt/`,
	Run: func(cmd *cobra.Command, args []string) {
		var ctx *w_dev.SltContext
		force, err := cmd.Flags().GetBool(ArgForce)
		if err != nil {
			cobra.CheckErr(err)
		}
		ctx, err = w_dev.SltLocate()
		if err != nil {
			cobra.CheckErr(err)
		}

		sltUpdateSiteToUse, err := sltUpdateSiteFromCmd(cmd)
		cobra.CheckErr(err)
		fmt.Printf("%v Using SLT update site: %s (%s)\n", _e(w_go.EmojiMagnifierRight), sltUpdateSiteToUse.Alias, sltUpdateSiteToUse.Path)

		if ctx != nil && !force {
			fmt.Printf("%v SLT is already installed at: %s\n", _e(w_go.EmojiCheck), ctx.BinaryLocation())
		} else {
			ctx, err = w_dev.SltGet(sltUpdateSiteToUse)
			cobra.CheckErr(err)
			fmt.Printf("%v SLT installed to: %s\n", _e(w_go.EmojiCheck), ctx.BinaryLocation())
		}

		sltVersion, err := ctx.RunAndPrintVersion()
		if err != nil {
			cobra.CheckErr(err)
		}
		fmt.Printf("%v %s\n", _e(w_go.EmojiMagnifierRight), strings.TrimSpace(sltVersion))
	},
}

func init() {
	sltCmd.AddCommand(sltInstallCmd)
	sltInstallCmd.Flags().BoolP(ArgForce, "f", false, "Force installation even if SLT is already installed.")
	addSltSiteFlag(sltInstallCmd)
}
