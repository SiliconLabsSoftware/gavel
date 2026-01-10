/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version string
var rootCmd = &cobra.Command{
	Use:   "gavel",
	Short: "Gavel is the Gen AI test suite.",
	Long:  "GAVEL stands for 'GenAi Validation and Evaluation of Llms'",
	Run: func(cmd *cobra.Command, args []string) {
		gavel := `Test suite for Silicon Labs Gen AI environment.
	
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

Version: ` + version
		fmt.Println(gavel)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func SetVersion(v string) {
	version = v
}

func init() {
}
