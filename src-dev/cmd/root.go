// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gavel-dev",
	Short: "Development-time interface.",
	Long:  `This is the development and CI script to drive the execution and CI of the main application.`,
}

func GavelVersion() string {
	ver, err := w_dev.ReadVersion("../src")
	if err != nil {
		fmt.Println("Error reading VERSION file:", err)
		panic("Can't read VERSION file")
	}
	return ver.String()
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
