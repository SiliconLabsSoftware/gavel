/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"silabs/gavel/validation"

	"github.com/spf13/cobra"
)

const ArgSuite = "suite"

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Executes a test suite.",
	Long:  `Passing in a test suite JSON file, this operation will exeute the suite and report the results.`,
	Run: func(cmd *cobra.Command, args []string) {
		fileName, err := cmd.Flags().GetString(ArgSuite)
		cobra.CheckErr(err)

		ctx, err := validation.CreateGavelContext()
		cobra.CheckErr(err)

		err = validation.RunSuiteFromFilename(ctx, fileName, _f())
		cobra.CheckErr(err)
	},
}

func init() {
	rootCmd.AddCommand(testCmd)

	testCmd.Flags().String(ArgSuite, "", "The test suite JSON file to execute.")
	testCmd.MarkFlagRequired(ArgSuite)
}
