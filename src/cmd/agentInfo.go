// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_agent"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var agentInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Show what the selected agent is and which environment variables matter",
	Long: `Prints a short description of the agent integration and lists environment
variables that Gavel documents as required or optional for that agent.`,
	Run: func(cmd *cobra.Command, args []string) {
		isAll, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)
		if isAll {
			names := ai_agent.AllAvailableAgents()
			for i, name := range names {
				if i > 0 {
					fmt.Println()
				}
				printAgentInfo(name)
			}
			return
		}
		printAgentInfo(selectedAgent)
	},
}

func printAgentInfo(registryKey string) {
	info, err := ai_agent.GetAgentCLIInfo(registryKey)
	cobra.CheckErr(err)

	fmt.Printf("%v Agent %q (%s)\n", _e(w_go.EmojiMagnifierRight), info.RegistryKey, info.DisplayName)
	state := "disabled"
	if info.Enabled {
		state = "enabled"
	}
	fmt.Printf("%v Registry state: %s\n", _e(w_go.EmojiPointRight), state)
	fmt.Printf("%v Documentation: %s\n", _e(w_go.EmojiGlobe), info.DocURL)
	fmt.Printf("%v CLI binary / command: %s\n", _e(w_go.EmojiRocket), info.Binary)
	fmt.Println()
	fmt.Printf("%v What this agent is:\n%s\n", _e(w_go.EmojiCoolGuy), info.Summary)
	fmt.Println()

	var required, optional []ai_agent.EnvVarDoc
	for _, ev := range info.EnvVars {
		if ev.Required {
			required = append(required, ev)
		} else {
			optional = append(optional, ev)
		}
	}

	fmt.Printf("%v Required environment variables (for the documented Gavel integration path):\n", _e(w_go.EmojiLock))
	if len(required) == 0 {
		fmt.Println("  (none)")
	} else {
		for _, ev := range required {
			fmt.Printf("  %v %s\n", _e(w_go.EmojiSubtree), ev.Name)
			fmt.Printf("    %s\n", wrapIndent(ev.Description, "    "))
		}
	}
	fmt.Println()

	fmt.Printf("%v Optional environment variables:\n", _e(w_go.EmojiPointRight))
	if len(optional) == 0 {
		fmt.Println("  (none)")
	} else {
		for _, ev := range optional {
			fmt.Printf("  %v %s\n", _e(w_go.EmojiSubtree), ev.Name)
			fmt.Printf("    %s\n", wrapIndent(ev.Description, "    "))
		}
	}

	if strings.TrimSpace(info.Notes) != "" {
		fmt.Println()
		fmt.Printf("%v Notes:\n%s\n", _e(w_go.EmojiWriting), wrapIndent(info.Notes, "  "))
	}
}

// wrapIndent indents every line of s with indent (for terminal display).
func wrapIndent(s, indent string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return indent
	}
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = indent + strings.TrimSpace(lines[i])
	}
	return strings.Join(lines, "\n")
}

func init() {
	agentCmd.AddCommand(agentInfoCmd)
}
