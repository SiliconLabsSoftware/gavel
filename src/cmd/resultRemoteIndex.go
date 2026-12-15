// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var resultRemoteIndexCmd = &cobra.Command{
	Use:   "remote-index",
	Short: "Rebuild index.json for the Artifactory results directory.",
	Long:  `Runs jf rt search on the Artifactory results path (same target as result upload) and uploads the listing as index.json (see util-go w_dev.CreateDirectoryIndex). Requires the jf CLI configured for your environment.`,
	Run: func(cmd *cobra.Command, args []string) {
		rtDir, err := cmd.Flags().GetString(ArgArtifactoryResultDir)
		cobra.CheckErr(err)

		rtRepo, err := cmd.Flags().GetString(ArgArtifactoryResultRepo)
		cobra.CheckErr(err)

		target := artifactoryResultTarget(rtRepo, rtDir)

		err = w_dev.CreateDirectoryIndex(target)
		cobra.CheckErr(err)

		fmt.Printf("%s index.json rebuilt for Artifactory location \"%s\"\n", _e(w_go.EmojiChart), target)
	},
}

func init() {
	resultCmd.AddCommand(resultRemoteIndexCmd)
	resultRemoteIndexCmd.Flags().String(ArgArtifactoryResultDir, "gavel/data/test", "Default Artifactory path (within the repo) for the remote index (used as suffix in target path if not included there)")
	resultRemoteIndexCmd.Flags().String(ArgArtifactoryResultRepo, "sw-arch-generic-tools", "Default Artifactory repo for the remote index (used as prefix in target path if not included there)")
}
