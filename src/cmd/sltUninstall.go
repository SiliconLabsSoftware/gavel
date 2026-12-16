// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var sltUninstallCmd = &cobra.Command{
	Use:     "uninstall",
	Aliases: []string{"remove"},
	Short:   "Removes the SLT installation.",
	Long:    `Deletes the SLT installation directory (~/.silabs/.slt/) created by gavel slt install. Same as "gavel slt remove".`,
	Run: func(cmd *cobra.Command, args []string) {
		err := w_dev.SltRemove()
		cobra.CheckErr(err)
		fmt.Printf("%v SLT installation removed.\n", _e(w_go.EmojiCheck))
	},
}

func init() {
	sltCmd.AddCommand(sltUninstallCmd)
}
