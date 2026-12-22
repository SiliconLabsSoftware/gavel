// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/spf13/cobra"
)

const versionPath = "../src"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version from src/VERSION",
	Long:  `Reads src/VERSION and prints the semantic version.`,
	Run: func(cmd *cobra.Command, args []string) {
		ver, err := w_dev.ReadVersion(versionPath)
		cobra.CheckErr(err)
		fmt.Println(ver.String())
	},
}

var versionCheckCmd = &cobra.Command{
	Use:   "check [tag]",
	Short: "Verify src/VERSION matches a release tag",
	Long: `Compares src/VERSION to the given tag (with or without a leading "v")
using util-go w_dev.MatchesVersion. Exits non-zero on mismatch.

On success, prints VERSION=<semver> on stdout (suitable for >> "$GITHUB_ENV")
and a short confirmation on stderr.

Example:
  ./g version check ${GITHUB_REF_NAME} >> "$GITHUB_ENV"`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tag := args[0]
		ok, err := w_dev.MatchesVersion(tag, versionPath)
		cobra.CheckErr(err)
		ver, err := w_dev.ReadVersion(versionPath)
		cobra.CheckErr(err)
		if !ok {
			cobra.CheckErr(fmt.Errorf("VERSION (%s) must match tag %s (expected v%s)", ver.String(), tag, ver.String()))
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "VERSION %s matches tag %s\n", ver.String(), tag)
		fmt.Printf("VERSION=%s\n", ver.String())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	versionCmd.AddCommand(versionCheckCmd)
}
