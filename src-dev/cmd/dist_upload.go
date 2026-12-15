// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

var distUploadCmd = &cobra.Command{
	Use:   "dist-upload",
	Short: "Upload the contents of dist/ to Artifactory via jf.",
	Long: `Uploads every file in the dist/ directory to the configured Artifactory path
using jf rt upload (see util-go w_dev.UploadDirectory). Requires the jf CLI configured
for your environment. Pass --destination (for example "my-repo/gavel/main/latest/").`,
	Run: func(cmd *cobra.Command, args []string) {
		destinationDirectory, err := cmd.Flags().GetString("destination")
		cobra.CheckErr(err)
		destinationDirectory = strings.TrimSpace(destinationDirectory)
		if destinationDirectory == "" {
			fmt.Fprintln(os.Stderr, "error: --destination is required (Artifactory repo/path/ prefix)")
			os.Exit(1)
		}
		if !strings.HasSuffix(destinationDirectory, "/") {
			destinationDirectory += "/"
		}

		clean, err := cmd.Flags().GetBool("clean")
		cobra.CheckErr(err)
		if clean {
			fmt.Println("Cleaning target directory before upload...")
			err = w_dev.CleanDirectory(destinationDirectory)
			cobra.CheckErr(err)
		}

		err = w_dev.UploadDirectory("../dist", destinationDirectory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dist-upload: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Uploaded dist/ to %s\n", destinationDirectory)
	},
}

func init() {
	rootCmd.AddCommand(distUploadCmd)
	distUploadCmd.Flags().String("destination", "", "Artifactory destination path prefix (required), e.g. my-repo/gavel/main/latest/")
	distUploadCmd.Flags().Bool("clean", false, "If set, first deletes all files in the target directory before uploading.")
}
