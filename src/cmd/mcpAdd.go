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

var mcpAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add an MCP server for the selected agent",
	Long:  `Adds an MCP server to the selected agent's config (e.g. ~/.cursor/mcp.json for Cursor). Use --type http with --url, or --type stdin with --command.`,
	Run: func(cmd *cobra.Command, args []string) {
		name, err := cmd.Flags().GetString(ArgMcpName)
		cobra.CheckErr(err)
		typ, err := cmd.Flags().GetString(ArgMcpType)
		cobra.CheckErr(err)
		url, err := cmd.Flags().GetString(ArgMcpUrl)
		cobra.CheckErr(err)
		command, err := cmd.Flags().GetString(ArgMcpCommand)
		cobra.CheckErr(err)
		apiToken, err := cmd.Flags().GetString(ArgMcpApiToken)
		cobra.CheckErr(err)

		if name == "" {
			cobra.CheckErr(fmt.Errorf("--%s is required", ArgMcpName))
		}
		var mcpType ai_agent.McpServerType
		switch typ {
		case string(ai_agent.HTTP):
			mcpType = ai_agent.HTTP
			if url == "" {
				cobra.CheckErr(fmt.Errorf("--%s is required for type %s", ArgMcpUrl, ai_agent.HTTP))
			}
		case string(ai_agent.STDIN):
			mcpType = ai_agent.STDIN
			if command == "" {
				cobra.CheckErr(fmt.Errorf("--%s is required for type %s", ArgMcpCommand, ai_agent.STDIN))
			}
		default:
			cobra.CheckErr(fmt.Errorf("--%s must be %s or %s", ArgMcpType, ai_agent.HTTP, ai_agent.STDIN))
		}

		rawHeaders, err := cmd.Flags().GetStringArray(ArgMcpHttpHeader)
		cobra.CheckErr(err)

		active, err := ai_agent.ActivateAgent(selectedAgent)
		cobra.CheckErr(err)
		var headers []ai_agent.HttpHeader
		if apiToken != "" {
			headers = append(headers, ai_agent.HttpHeader{
				HeaderName:    "Authorization",
				HeaderContent: "Bearer " + apiToken,
			})
		}
		for _, raw := range rawHeaders {
			idx := strings.Index(raw, ":")
			if idx < 0 {
				cobra.CheckErr(fmt.Errorf("invalid --%s value %q: expected format header_name:header_content", ArgMcpHttpHeader, raw))
			}
			headers = append(headers, ai_agent.HttpHeader{
				HeaderName:    raw[:idx],
				HeaderContent: raw[idx+1:],
			})
		}
		server := &ai_agent.McpServer{
			Name:        name,
			Type:        mcpType,
			Url:         url,
			Command:     command,
			HttpHeaders: headers,
		}
		err = active.AddMcpServer(name, server)
		cobra.CheckErr(err)
		fmt.Printf("%v Added MCP server %q for %s.\n", _e(w_go.EmojiCheck), name, selectedAgent)
	},
}

func init() {
	mcpCmd.AddCommand(mcpAddCmd)
	mcpAddCmd.Flags().String(ArgMcpName, "", "Name of the MCP server (config key)")
	mcpAddCmd.Flags().String(ArgMcpType, "", "Transport type: http or stdin")
	mcpAddCmd.Flags().String(ArgMcpUrl, "", "URL for type=http")
	mcpAddCmd.Flags().String(ArgMcpCommand, "", "Command for type=stdin")
	mcpAddCmd.Flags().String(ArgMcpApiToken, "", "API token sent as Bearer auth header (HTTP only)")
	mcpAddCmd.Flags().StringArray(ArgMcpHttpHeader, nil, "HTTP header in header_name:header_content format (can be specified multiple times)")
	mcpAddCmd.MarkFlagRequired(ArgMcpName)
	mcpAddCmd.MarkFlagRequired(ArgMcpType)
}
