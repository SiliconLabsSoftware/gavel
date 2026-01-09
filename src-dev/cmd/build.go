/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"silabs/gavel/gavel-dev/dev"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Builds gavel",
	Long:  `Executes the building of the whole repo.`,
	Run: func(cmd *cobra.Command, args []string) {
		buildAll, err := cmd.Flags().GetBool("all")
		cobra.CheckErr(err)
		os, err := cmd.Flags().GetString("os")
		cobra.CheckErr(err)
		arch, err := cmd.Flags().GetString("arch")
		cobra.CheckErr(err)

		if buildAll {
			for _, os := range []string{"linux", "darwin", "windows"} {
				for _, arch := range []string{"amd64", "arm64"} {
					_, err = dev.BuildGavel(os, arch)
					cobra.CheckErr(err)
				}
			}
		} else {
			_, err = dev.BuildGavel(os, arch)
			cobra.CheckErr(err)
		}
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
	buildCmd.Flags().String("os", "", "GOOS to be used: linux, darwin, windows")
	buildCmd.Flags().String("arch", "", "GOARCH to be used: amd64, arm64")
	buildCmd.Flags().Bool("all", false, "Build for all architectures and OSes")
}
