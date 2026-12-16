// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/SiliconLabsSoftware/gavel/benchmark"

	"github.com/spf13/cobra"
)

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Executes a test suite.",
	Long:  `Passing in a test suite JSON file, this operation will exeute the suite and report the results.`,
	Run: func(cmd *cobra.Command, args []string) {
		fileName, err := cmd.Flags().GetString(ArgSuite)
		cobra.CheckErr(err)

		stopOnError, err := cmd.Flags().GetBool(ArgStopOnError)
		cobra.CheckErr(err)

		ctx, err := benchmark.CreateGavelContext(selectedAgent, agentTimeout())
		cobra.CheckErr(err)

		err = benchmark.ExecuteSuiteFromFilename(ctx, fileName, stopOnError, _f())
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(testCmd)
	testCmd.Flags().String(ArgSuite, "", "The test suite JSON file to execute.")
	testCmd.Flags().Bool(ArgStopOnError, false, "Stop executing the suite after the first test failure. Note that low score is not a failure.")
	testCmd.MarkFlagRequired(ArgSuite)
}
