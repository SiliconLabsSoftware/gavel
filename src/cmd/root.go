// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var noEmoji = false
var quiet = false
var localConfig = false
var selectedAgent = ai_agent.DefaultAgent()
var agentTimeoutSeconds int

// EnvGavelResultsDashboardURL optionally names a results dashboard to print after upload.
const EnvGavelResultsDashboardURL = "GAVEL_RESULTS_DASHBOARD_URL"

var version string
var rootCmd = &cobra.Command{
	Use:   "gavel",
	Short: "Gavel is the Gen AI test suite.",
	Long:  "GAVEL stands for 'Genai Agent Validation and Evaluation Laboratory'",
	Run: func(cmd *cobra.Command, args []string) {
		gavel := `%v Test suite for Silicon Labs Gen AI environment.

GAVEL stands for "Genai Agent Validation and Evaluation Laboratory"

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

func _eNo() bool {
	return noEmoji
}

func _f() *w_go.FeedbackStyle {
	return &w_go.FeedbackStyle{
		NoEmoji: noEmoji,
		Quiet:   quiet,
	}
}

func agentTimeout() time.Duration {
	if agentTimeoutSeconds <= 0 {
		return 0
	}
	return time.Duration(agentTimeoutSeconds) * time.Second
}

func Execute() {
	applyDefaultServerFlag()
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
	rootCmd.PersistentFlags().BoolVar(&localConfig, ArgLocal, false, "Use only ~/.silabs/gavel/ai-configuration.json; do not fetch a remote AI configuration")
	rootCmd.PersistentFlags().StringVarP(&selectedAgent, ArgAgent, "a", ai_agent.DefaultAgent(), "The agent to use: "+strings.Join(ai_agent.AllAvailableAgents(), ", "))
	rootCmd.PersistentFlags().IntVar(&agentTimeoutSeconds, ArgAgentTimeout, 0, "Maximum seconds for a single agent prompt (0 = no limit).")
}
