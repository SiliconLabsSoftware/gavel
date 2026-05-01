/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var sltRecipeCmd = &cobra.Command{
	Use:   "recipe",
	Short: "Prints the built-in slt recipe.",
	Run: func(cmd *cobra.Command, args []string) {
		// Unpack the content of aiSdkInstallToml and print it to the console for now.
		fmt.Println(aiSdkInstallToml)

	},
}

func init() {
	sltCmd.AddCommand(sltRecipeCmd)
}
