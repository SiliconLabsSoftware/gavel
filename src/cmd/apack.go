// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/SiliconLabsSoftware/util-go/w_apack"
	"github.com/spf13/cobra"
)

// apackCmd represents the apack command
var apackCmd = &cobra.Command{
	Use:   "apack",
	Short: "Commands to manipulate adapter packs.",
	Long:  `You can use these commands to manage, inspect and execute adapter packs.`,
}

func init() {
	rootCmd.AddCommand(apackCmd)
}

// resolveLoadedRegistry returns packs from -a when set, otherwise from ~/.silabs/apack-registry.json.
func resolveLoadedRegistry(cmd *cobra.Command) (w_apack.LoadedRegistry, error) {
	apack, err := cmd.Flags().GetString("apack")
	if err != nil {
		return w_apack.LoadedRegistry{}, err
	}
	if apack != "" {
		return w_apack.LoadedRegistryFromDirectory(apack), nil
	}
	return w_apack.LoadRegistry()
}
