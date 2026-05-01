/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var resultUploadCmd = &cobra.Command{
	Use:   "upload [flags] <artifactory-directory>",
	Short: "Upload all files in the local result directory to Artifactory via jf.",
	Long: `Uploads every file in the local result directory (default ./result) to the given Artifactory path using jf rt upload (see util-go w_dev.UploadDirectory). Requires the jf CLI configured for your environment.

The artifactory-directory argument is the target path in Artifactory (for example a repo/path/prefix ending with /).`,
	Run: func(cmd *cobra.Command, args []string) {
		rtDir, err := cmd.Flags().GetString(ArgArtifactoryResultDir)
		cobra.CheckErr(err)

		rtRepo, err := cmd.Flags().GetString(ArgArtifactoryResultRepo)
		cobra.CheckErr(err)

		localDir, err := cmd.Flags().GetString(ArgLocalResultDir)
		cobra.CheckErr(err)

		target := rtRepo
		if target != "" && !strings.HasSuffix(target, "/") {
			target += "/"
		}
		target += rtDir
		if target != "" && !strings.HasSuffix(target, "/") {
			target += "/"
		}

		err = w_dev.UploadDirectory(localDir, target)
		cobra.CheckErr(err)

		fmt.Printf("%s Results have been uploaded from directory \"%s\" to Artifactory location \"%s\"\n", _e(w_go.EmojiChart), localDir, target)
		fmt.Printf("%s Visualizations are available at %s\n", _e(w_go.EmojiGlobe), grafanaUrl)
	},
}

func init() {
	resultCmd.AddCommand(resultUploadCmd)
	resultUploadCmd.Flags().StringP(ArgLocalResultDir, "d", "result", "Local directory containing result files to upload")
	resultUploadCmd.Flags().String(ArgArtifactoryResultDir, "gavel/data/test", "Default Artifactory path (within the repo) to upload results to (used as suffix in target path if not included there)")
	resultUploadCmd.Flags().String(ArgArtifactoryResultRepo, "sw-arch-generic-tools", "Default Artifactory repo to upload results to (used as prefix in target path if not included there)")
}
