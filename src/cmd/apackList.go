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

// apackListCmd represents the apackList command
var apackListCmd = &cobra.Command{
	Use:   "list",
	Short: "List adapter packs from a path or the registry.",
	Long: `Lists adapter packs. With --apack, loads that path as a single-entry registry.
Without --apack, reads ~/.silabs/apack-registry.json and lists each registered pack.
Packs that failed to load are still shown, prefixed with an error marker and the load error.`,
	Run: func(cmd *cobra.Command, args []string) {
		registry, err := resolveLoadedRegistry(cmd)
		cobra.CheckErr(err)

		packs := registry.Packs()
		if len(packs) == 0 {
			fmt.Println("No adapter packs found.")
			return
		}

		for _, registered := range packs {
			if registered.State() != w_apack.AdapterPackLoadStateLoadSuccess || registered.AdapterPack() == nil {
				errMsg := "unknown load error"
				if registered.LoadError() != nil {
					errMsg = registered.LoadError().Error()
				}
				fmt.Printf("%v %s\n", _e(w_go.EmojiFail), registered.Directory())
				fmt.Printf("  %s %s\n", w_go.EmojiSubtree.Emoji(_eNo()), errMsg)
				continue
			}
			fmt.Println(registered.AdapterPack().String(_eNo()))
		}
	},
}

func init() {
	apackCmd.AddCommand(apackListCmd)
	apackListCmd.Flags().String("apack", "", "Location to directory or specific apack.json file. If omitted, use the registry.")
}
