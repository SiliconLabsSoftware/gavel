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

var apackRemoveCmd = &cobra.Command{
	Use:   "remove [directory]",
	Short: "Remove an adapter pack directory from the registry.",
	Long:  `Removes the given directory from ~/.silabs/apack-registry.json if it is listed.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		directory := args[0]
		removed, err := w_apack.RemoveRegistryDirectory(directory)
		cobra.CheckErr(err)
		if removed {
			fmt.Printf("%v Removed %s from the adapter pack registry.\n", _e(w_go.EmojiCheck), directory)
		} else {
			fmt.Printf("%v %s was not in the adapter pack registry.\n", _e(w_go.EmojiWarning), directory)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackRemoveCmd)
}
