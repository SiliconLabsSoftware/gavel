// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Builds and runs gavel program.",
	Long:  `Useful shortcut to execute gavel via the dev script.`,
	Run: func(cmd *cobra.Command, args []string) {
		exeFile, err := buildGavel(GavelVersion(), "", "")
		cobra.CheckErr(err)
		root, err := repoRoot()
		cobra.CheckErr(err)
		run := exec.Command(exeFile, args...)
		run.Dir = root
		run.Stdout = os.Stdout
		run.Stderr = os.Stderr
		run.Stdin = os.Stdin
		fmt.Printf("Running %s, in directory %s with args: %v\n", exeFile, root, args)
		cobra.CheckErr(run.Run())
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
