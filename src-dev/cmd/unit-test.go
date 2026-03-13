/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path"

	"github.com/spf13/cobra"
)

var unitTestCmd = &cobra.Command{
	Use:   "unit-test",
	Short: "Runs unit tests for the gavel source.",
	Long:  `Executes 'go test ./...' in the src/ directory and reports results.`,
	Run: func(cmd *cobra.Command, args []string) {
		verbose, _ := cmd.Flags().GetBool("verbose")
		cover, _ := cmd.Flags().GetBool("cover")

		err := RunUnitTests("../src", verbose, cover)
		cobra.CheckErr(err)
	},
}

func RunUnitTests(srcDir string, verbose bool, showCoverage bool) error {
	wd, err := os.Getwd()
	if err != nil {
		return err
	}
	d := path.Join(wd, srcDir)

	testArgs := []string{"test", "./..."}
	if verbose {
		testArgs = append(testArgs, "-v")
	}
	if showCoverage {
		testArgs = append(testArgs, "-cover")
	}
	testArgs = append(testArgs, "-count=1")

	fmt.Printf("Running unit tests in %s\n", d)
	goCmd := exec.Command("go", testArgs...)
	goCmd.Dir = d
	goCmd.Stdout = os.Stdout
	goCmd.Stderr = os.Stderr

	return goCmd.Run()
}

func init() {
	rootCmd.AddCommand(unitTestCmd)
	unitTestCmd.Flags().BoolP("verbose", "v", false, "Verbose test output")
	unitTestCmd.Flags().Bool("cover", false, "Show coverage summary")
}
