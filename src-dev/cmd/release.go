/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"silabs/util/w_dev"

	"github.com/spf13/cobra"
)

const argReleasePush = "push"

var releaseCmd = &cobra.Command{
	Use:   "release",
	Short: "Create a release-x.y.z git tag from src/VERSION",
	Long: `Reads the version from src/VERSION, creates a lightweight git tag named
release-<version> at the current HEAD. With --push, also pushes the tag to origin.`,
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
		tagName := "release-" + version

		doPush, err := cmd.Flags().GetBool(argReleasePush)
		cobra.CheckErr(err)

		err = w_dev.CreateTag(tagName, doPush)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Created tag %s\n", tagName)
		if doPush {
			fmt.Println("Pushed tag to origin")
		}
	},
}

func init() {
	rootCmd.AddCommand(releaseCmd)
	releaseCmd.Flags().Bool(argReleasePush, false, "Push the tag to origin after creating it")
}
