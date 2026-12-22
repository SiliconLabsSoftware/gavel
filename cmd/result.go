// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var resultCmd = &cobra.Command{
	Use:   "result",
	Short: "Commands for working with Gavel result JSON files",
	Long:  `Subcommands list, upload, remote-index, or remote-list suite result files produced by test runs.`,
}

func artifactoryResultTarget(rtRepo, rtDir string) string {
	target := rtRepo
	if target != "" && !strings.HasSuffix(target, "/") {
		target += "/"
	}
	target += rtDir
	if target != "" && !strings.HasSuffix(target, "/") {
		target += "/"
	}
	return target
}

func init() {
	rootCmd.AddCommand(resultCmd)
}
