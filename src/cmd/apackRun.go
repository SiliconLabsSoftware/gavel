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

var apackRunCmd = &cobra.Command{
	Use:   "run",
	Short: "Run a function from an adapter pack.",
	Long: `Reads adapter packs from --apack or from ~/.silabs/apack-registry.json and
executes the first function that matches the given name.`,
	Run: func(cmd *cobra.Command, args []string) {
		function, err := cmd.Flags().GetString("function")
		cobra.CheckErr(err)
		if function == "" {
			fmt.Println("Please provide the name of the function to execute using the --function flag.")
			return
		}

		registry, err := resolveLoadedRegistry(cmd)
		cobra.CheckErr(err)

		fn, actualAp, isFound := registry.FindFunctionByName(function)
		if !isFound {
			fmt.Printf("Function with name '%s' not found in the provided adapter pack(s).\n", function)
			return
		}

		fmt.Printf("%v Executing function '%s' ...\n", _e(w_go.EmojiRocket), function)
		res, err := actualAp.RunUntilFinished(fn, make(w_apack.ArgMap), make(w_apack.Options), []string{}, ".", func(line string) { fmt.Println(line) })
		cobra.CheckErr(err)
		fmt.Println(res)
	},
}

func init() {
	apackCmd.AddCommand(apackRunCmd)
	apackRunCmd.Flags().StringP("function", "f", "", "Execute a first function with this name.")
	apackRunCmd.Flags().String("apack", "", "Location to directory or specific apack.json file. If omitted, use the registry.")
	apackRunCmd.MarkFlagRequired("function")
}
