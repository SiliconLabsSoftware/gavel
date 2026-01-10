/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"
	"silabs/wing/w_go"

	"github.com/spf13/cobra"
)

var useEmoji = true

var version string
var rootCmd = &cobra.Command{
	Use:   "gavel",
	Short: "Gavel is the Gen AI test suite.",
	Long:  "GAVEL stands for 'GenAi Validation and Evaluation of Llms'",
	Run: func(cmd *cobra.Command, args []string) {
		gavel := `%v Test suite for Silicon Labs Gen AI environment.
	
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

%v Version: ` + version + "\n"
		fmt.Printf(gavel, _e(w_go.EmojiCoolGuy), _e(w_go.EmojiMagnifierRight))
	},
}

func _e(emoji w_go.EmojiType) string {
	return emoji.Emoji(useEmoji)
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
	rootCmd.Flags().BoolP("", "v", false, "Enable verbose operation")
	rootCmd.Flags().BoolVarP(&useEmoji, "no-emoji", "n", false, "Disable emoji output")
}
