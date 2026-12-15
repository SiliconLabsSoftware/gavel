// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

var resultRemoteListCmd = &cobra.Command{
	Use:   "remote-list",
	Short: "Print a JSON listing of the Artifactory results directory.",
	Long:  `Runs jf rt search on the Artifactory results path (same target as result upload) and prints the JSON listing (see util-go w_dev.DirectoryListRaw). Requires the jf CLI configured for your environment.`,
	Run: func(cmd *cobra.Command, args []string) {
		rtDir, err := cmd.Flags().GetString(ArgArtifactoryResultDir)
		cobra.CheckErr(err)

		rtRepo, err := cmd.Flags().GetString(ArgArtifactoryResultRepo)
		cobra.CheckErr(err)

		target := artifactoryResultTarget(rtRepo, rtDir)

		jsonContent, err := w_dev.DirectoryListRaw(target)
		cobra.CheckErr(err)

		fmt.Print(jsonContent)
	},
}

func init() {
	resultCmd.AddCommand(resultRemoteListCmd)
	resultRemoteListCmd.Flags().String(ArgArtifactoryResultDir, "gavel/data/test", "Default Artifactory path (within the repo) for the remote listing (used as suffix in target path if not included there)")
	resultRemoteListCmd.Flags().String(ArgArtifactoryResultRepo, "sw-arch-generic-tools", "Default Artifactory repo for the remote listing (used as prefix in target path if not included there)")
}
