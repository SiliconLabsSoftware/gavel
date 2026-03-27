/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"fmt"
	"os"
	"silabs/gavel/agent"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var noEmoji = false
var quiet = false
var selectedAgent = agent.DefaultAgent()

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
    |"""""""|_.-._,.---------.,_.-.
    |       | | |               | |
    |       |_| |_             _| |
    |_______| '-' ` + "`" + `'---------'` + "`" + ` '-'
    )"""""""(
   /_________\
   ` + "`" + `'-------'` + "'" + `
 .-------------.
/_______________\

%v Version: ` + version + "\n"
		fmt.Printf(gavel, _e(w_go.EmojiCoolGuy), _e(w_go.EmojiMagnifierRight))
		fmt.Println("For help, type: gavel --help")
	},
}

func _e(emoji w_go.EmojiType) string {
	return emoji.Emoji(noEmoji)
}

func _f() *w_go.FeedbackStyle {
	return &w_go.FeedbackStyle{
		NoEmoji: noEmoji,
		Quiet:   quiet,
	}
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
	rootCmd.PersistentFlags().BoolVarP(&quiet, ArgQuiet, "q", false, "Be quiet and only print the results")
	rootCmd.PersistentFlags().BoolVarP(&noEmoji, ArgNoEmoji, "n", false, "Disable emoji output")
	rootCmd.PersistentFlags().StringVarP(&selectedAgent, ArgAgent, "a", agent.DefaultAgent(), "The agent to use: "+strings.Join(agent.AllAvailableAgents(), ", "))
}
