/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "gavel",
	Short: "Gavel is the Gen AI test suite.",
	Long: `Test suite for Silicon Labs Gen AI environment.
	
GAVEL stands for "GenAi Validation and Evaluation of Llms"

   ___________
   \         /
    )_______(
    |"""""""|_.-._,.---------.,_.-._
    |       | | |               | | ''-.
    |       |_| |_             _| |_..-'
    |_______| '-' ` + "`" + `'---------'` + "`" + ` '-'
    )"""""""(
   /_________\
   ` + "`" + `'-------'` + "'" + `
 .-------------.
/_______________\
	`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
}
