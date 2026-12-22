// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"path/filepath"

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
			err = RunUnitTests(appSourceDir, false, true)
			cobra.CheckErr(err)
			fmt.Println("Unit tests passed.")
		}

		if buildAll {
			exeFiles, err := buildGavelAllPlatforms(GavelVersion())
			cobra.CheckErr(err)
			fmt.Printf("All files built:\n")
			for _, exeFile := range exeFiles {
				fmt.Printf("  - %s\n", exeFile)
			}
		} else {
			exeFile, err := buildGavel(GavelVersion(), targetOS, arch)
			cobra.CheckErr(err)
			fmt.Printf("All files built:\n")
			fmt.Printf("  - %s\n", exeFile)
			root, err := repoRoot()
			cobra.CheckErr(err)
			fmt.Printf("Binary at repo root: %s\n", filepath.Join(root, "gavel"))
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
