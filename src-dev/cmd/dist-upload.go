/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

// destinationDirectory is the Artifactory repository path (jf rt upload target).
const destinationDirectory = "sw-arch-generic-tools/gavel/main/latest/"

var distUploadCmd = &cobra.Command{
	Use:   "dist-upload",
	Short: "Upload the contents of dist/ to Artifactory via jf.",
	Long: `Uploads every file in the dist/ directory to the configured Artifactory path
using jf rt upload (see util-go w_dev.UploadDirectory). Requires the jf CLI configured
for your environment.`,
	Run: func(cmd *cobra.Command, args []string) {
		err := w_dev.UploadDirectory("../dist", destinationDirectory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "dist-upload: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Uploaded dist/ to %s\n", destinationDirectory)
	},
}

func init() {
	rootCmd.AddCommand(distUploadCmd)
}
