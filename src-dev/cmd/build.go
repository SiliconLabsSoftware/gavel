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

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Builds gavel",
	Long:  `Executes the building of the whole repo.`,
	Run: func(cmd *cobra.Command, args []string) {
		buildAll, err := cmd.Flags().GetBool("all")
		cobra.CheckErr(err)
		targetOS, err := cmd.Flags().GetString("os")
		cobra.CheckErr(err)
		arch, err := cmd.Flags().GetString("arch")
		cobra.CheckErr(err)
		skipTests, err := cmd.Flags().GetBool("skip-tests")
		cobra.CheckErr(err)

		if !skipTests {
			fmt.Println("Running unit tests before building...")
			err = RunUnitTests("../src", false, true)
			cobra.CheckErr(err)
			fmt.Println("Unit tests passed.")
		}

		if buildAll {
			exeFiles, err := w_dev.BuildGoProgramInSourceDirectoryForAllPlatforms("gavel", "../src", GavelVersion(), "../dist")
			cobra.CheckErr(err)
			fmt.Printf("All files built:\n")
			for _, exeFile := range exeFiles {
				fmt.Printf("  - %s\n", exeFile)
			}
		} else {
			exeFile, err := w_dev.BuildGoProgramInSourceDirectory("gavel", "../src", GavelVersion(), "../dist", targetOS, arch)
			cobra.CheckErr(err)
			fmt.Printf("All files built:\n")
			fmt.Printf("  - %s\n", exeFile)

			symlink := "../gavel"
			_ = os.Remove(symlink)
			err = os.Symlink("src/gavel", symlink)
			cobra.CheckErr(err)
			fmt.Printf("Symlink created: gavel -> src/gavel\n")
		}
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
	buildCmd.Flags().String("os", "", "GOOS to be used: linux, darwin, windows")
	buildCmd.Flags().String("arch", "", "GOARCH to be used: amd64, arm64")
	buildCmd.Flags().Bool("all", false, "Build for all architectures and OSes")
	buildCmd.Flags().Bool("skip-tests", false, "Skip running unit tests before building")
}
