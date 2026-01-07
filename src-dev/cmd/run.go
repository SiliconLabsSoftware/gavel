/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"os/exec"

	"github.com/spf13/cobra"
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Builds and runs gavel program.",
	Long:  `Useful shortcut to execute gavel via the dev script.`,
	Run: func(cmd *cobra.Command, args []string) {
		c := exec.Command("go", "run", ".")
		c.Dir = "../src/"
		out, err := c.CombinedOutput()
		cobra.CheckErr(err)
		fmt.Printf("Command executed successfully:\n%s", string(out))
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}
