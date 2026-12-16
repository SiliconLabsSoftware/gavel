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

const argReleasePush = "push"

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Create a vX.Y.Z git tag from src/VERSION",
	Long: `Reads the version from src/VERSION, creates a lightweight git tag named
v<version> at the current HEAD. Omit --push to create the tag locally only.
With --push <remote>, also pushes the tag to that git remote.`,
	Run: func(cmd *cobra.Command, args []string) {
		data, err := os.ReadFile("../src/VERSION")
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to read src/VERSION: %v\n", err)
			os.Exit(1)
		}
		version := strings.TrimSpace(string(data))
		if version == "" {
			fmt.Fprintln(os.Stderr, "src/VERSION is empty")
			os.Exit(1)
		}
		tagName := "v" + version

		remote, err := cmd.Flags().GetString(argReleasePush)
		cobra.CheckErr(err)
		remote = strings.TrimSpace(remote)
		if cmd.Flags().Changed(argReleasePush) && remote == "" {
			fmt.Fprintln(os.Stderr, "error: --push requires a non-empty remote name (e.g. --push origin)")
			os.Exit(1)
		}

		err = w_dev.CreateTag(tagName, remote)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Created tag %s\n", tagName)
		if remote != "" {
			fmt.Printf("Pushed tag to remote %s\n", remote)
		}
	},
}

func init() {
	rootCmd.AddCommand(releaseCmd)
	releaseCmd.Flags().String(argReleasePush, "", "Push the tag to this git remote after creating it (omit for local only)")
}
