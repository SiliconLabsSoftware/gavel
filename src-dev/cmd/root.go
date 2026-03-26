/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gavel-dev",
	Short: "Development-time interface.",
	Long:  `This is the development and CI script to drive the execution and CI of the main application.`,
}

func GavelVersion() string {
	// Read the VERSION file and return its content
	data, err := os.ReadFile("../src/VERSION")
	if err != nil {
		fmt.Println("Error reading VERSION file:", err)
		panic("Can't read VERSION file")
	}
	return strings.TrimSpace(string(data))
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
