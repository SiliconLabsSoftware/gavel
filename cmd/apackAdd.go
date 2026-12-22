// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_apack"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/spf13/cobra"
)

var apackAddCmd = &cobra.Command{
	Use:   "add [directory]",
	Short: "Add an adapter pack directory to the registry.",
	Long:  `Appends the given directory to ~/.silabs/apack-registry.json if it is not already listed.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		directory := args[0]
		added, err := w_apack.AddRegistryDirectory(directory)
		cobra.CheckErr(err)
		if added {
			fmt.Printf("%v Added %s to the adapter pack registry.\n", _e(w_go.EmojiCheck), directory)
		} else {
			fmt.Printf("%v %s is already in the adapter pack registry.\n", _e(w_go.EmojiWarning), directory)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackAddCmd)
}
