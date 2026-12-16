// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_apack"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/spf13/cobra"
)

var apackValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate adapter pack JSON files.",
	Long: `Validates apack.json (or apack-link.json) against the Adapter Pack Specification.
With --apack, validates that path. Without --apack, validates each directory in ~/.silabs/apack-registry.json.
Entries that failed to load are reported with an error marker.`,
	Run: func(cmd *cobra.Command, args []string) {
		registry, err := resolveLoadedRegistry(cmd)
		cobra.CheckErr(err)

		packs := registry.Packs()
		if len(packs) == 0 {
			fmt.Println("No adapter packs found.")
			return
		}

		failed := false
		for _, registered := range packs {
			directory := registered.Directory()
			if registered.State() != w_apack.AdapterPackLoadStateLoadSuccess {
				errMsg := "unknown load error"
				if registered.LoadError() != nil {
					errMsg = registered.LoadError().Error()
				}
				fmt.Printf("%v %s\n", _e(w_go.EmojiFail), directory)
				fmt.Printf("  %s %s\n", w_go.EmojiSubtree.Emoji(_eNo()), errMsg)
				failed = true
				continue
			}

			ok, warnings, err := w_apack.ValidateApackJson(directory)
			if err != nil {
				fmt.Printf("%v Validation failed for %s:\n%s\n", _e(w_go.EmojiWarning), directory, err)
				if warnings != "" {
					fmt.Printf("%v Warnings:\n%s\n", _e(w_go.EmojiWarning), warnings)
				}
				failed = true
				continue
			}
			if ok {
				fmt.Printf("%v %s is valid.\n", _e(w_go.EmojiCheck), directory)
				if warnings != "" {
					fmt.Printf("%v Warnings:\n%s\n", _e(w_go.EmojiWarning), warnings)
				}
			}
		}

		if failed {
			os.Exit(1)
		}
	},
}

func init() {
	apackCmd.AddCommand(apackValidateCmd)
	apackValidateCmd.Flags().String("apack", "", "Path to the apack.json file or directory to validate. If omitted, use the registry.")
}
