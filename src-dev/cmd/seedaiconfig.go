// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

const localAIConfigContents = `{"paths":{},"llm_hosts":[]}
`

var seedAIConfigCmd = &cobra.Command{
	Use:   "seedaiconfig",
	Short: "Write a minimal ~/.silabs/gavel/ai-configuration.json",
	Long: `Creates ~/.silabs/gavel/ai-configuration.json with empty paths and llm_hosts
so gavel can run with --local on CI runners that have no remote AI configuration.`,
	Run: func(cmd *cobra.Command, args []string) {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		dir := filepath.Join(home, ".silabs", "gavel")
		cobra.CheckErr(os.MkdirAll(dir, 0o755))
		path := filepath.Join(dir, "ai-configuration.json")
		cobra.CheckErr(os.WriteFile(path, []byte(localAIConfigContents), 0o644))
		fmt.Printf("Wrote %s\n", path)
	},
}

func init() {
	rootCmd.AddCommand(seedAIConfigCmd)
}
