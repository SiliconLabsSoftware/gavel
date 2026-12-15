// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var sltLocateCmd = &cobra.Command{
	Use:   "locate",
	Short: "Locates the SLT binary.",
	Long:  `Run this to print out the location of the SLT binary.`,
	Run: func(cmd *cobra.Command, args []string) {
		ctx, err := w_dev.SltLocate()
		if err != nil {
			cobra.CheckErr(err)
		}
		if ctx == nil {
			fmt.Printf("%v Could not find slt binary. Please run `gavel slt install` to install it.\n", _e(w_go.EmojiFail))
		} else {
			version, err := ctx.RunAndPrintVersion()
			if err != nil {
				cobra.CheckErr(err)
			}
			fmt.Printf("%v SLT is available at: %s\n%v %s\n", _e(w_go.EmojiCheck), ctx.BinaryLocation(), _e(w_go.EmojiMagnifierRight), strings.TrimSpace(version))
			info, err := ctx.ReadInstallInfo()
			if err != nil {
				if os.IsNotExist(err) {
					fmt.Printf("%v WARNING: slt-info.json not found\n", _e(w_go.EmojiWarning))
				} else {
					cobra.CheckErr(err)
				}
			} else {
				fmt.Printf("  %v sourceUrl: %s\n", _e(w_go.EmojiSubtree), info.SourceURL)
				fmt.Printf("  %v updateSite: %s\n", _e(w_go.EmojiSubtree), info.UpdateSite)
			}
		}
	},
}

func init() {
	sltCmd.AddCommand(sltLocateCmd)
}
