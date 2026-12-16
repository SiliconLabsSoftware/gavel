// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_apack"
	"github.com/spf13/cobra"
)

var apackPathsCmd = &cobra.Command{
	Use:   "paths",
	Short: "Print registered adapter pack directory paths.",
	Long:  `Prints the directory paths stored in ~/.silabs/apack-registry.json without loading any adapter packs.`,
	Run: func(cmd *cobra.Command, args []string) {
		directories, err := w_apack.ListRegistryDirectories()
		cobra.CheckErr(err)
		for _, directory := range directories {
			fmt.Println(directory)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackPathsCmd)
}
