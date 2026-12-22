// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/spf13/cobra"
)

// appSourceDir is the main gavel module root relative to src-dev/ (repo root).
const appSourceDir = ".."

const distDir = "../dist"

var rootCmd = &cobra.Command{
	Use:   "gavel-dev",
	Short: "Development-time interface.",
	Long:  `This is the development and CI script to drive the execution and CI of the main application.`,
}

func GavelVersion() string {
	ver, err := w_dev.ReadVersion(appSourceDir)
	if err != nil {
		fmt.Println("Error reading VERSION file:", err)
		panic("Can't read VERSION file")
	}
	return ver.String()
}

// repoRoot returns the absolute path to the repository root (main module).
func repoRoot() (string, error) {
	return filepath.Abs(appSourceDir)
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().BoolP("verbose", "v", false, "Enable verbose operation")
}
