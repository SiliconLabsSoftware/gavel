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

var distUploadCmd = &cobra.Command{
	Use:   "dist-upload",
	Short: "Upload the contents of dist/ to Artifactory via jf.",
	Long: `Uploads every file in the dist/ directory to the configured Artifactory path
using jf rt upload (see util-go w_dev.UploadDirectory). Requires the jf CLI configured
for your environment.`,
	Run: func(cmd *cobra.Command, args []string) {

		branch, err := cmd.Flags().GetString("branch")
		cobra.CheckErr(err)
		destinationDirectory := fmt.Sprintf("sw-arch-generic-tools/gavel/%s/latest/", branch)

		clean, err := cmd.Flags().GetBool("clean")
		cobra.CheckErr(err)
		if clean {
			fmt.Println("Cleaning target directory before upload...")
			err = w_dev.CleanDirectory(destinationDirectory)
			cobra.CheckErr(err)
		}

		err = w_dev.UploadDirectory("../dist", destinationDirectory)
		cobra.CheckErr(err)

		if err != nil {
			fmt.Fprintf(os.Stderr, "dist-upload: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Uploaded dist/ to %s\n", destinationDirectory)
	},
}

func init() {
	rootCmd.AddCommand(distUploadCmd)
	distUploadCmd.Flags().String("branch", "main", "Specify a branch from which this is released, to use in path.")
	distUploadCmd.Flags().Bool("clean", false, "If set, first deletes all files in the target directory before uploading.")
}
