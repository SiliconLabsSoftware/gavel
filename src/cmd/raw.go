// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
)

var rawCmd = &cobra.Command{
	Use:   "raw",
	Short: "Commands that access LLMs directly, without using agent.",
	Long:  `These commands are called 'raw' commands, because they don't use agent.`,
}

func getServerContext(cmd *cobra.Command) ai_llm.LlmContext {
	timeout, err := cmd.Flags().GetInt("timeout")
	cobra.CheckErr(err)
	ai_llm.SetHttpTimeoutSeconds(timeout)
	svr, err := cmd.Flags().GetString("server")
	cobra.CheckErr(err)
	if svr == "" {
		server := ai_llm.DefaultServer()
		if server == nil {
			cobra.CheckErr(fmt.Errorf("no LLM servers registered"))
		}
		svr = server.Name
	}
	lModel, err := cmd.Flags().GetString("llm")
	cobra.CheckErr(err)
	eModel, err := cmd.Flags().GetString("emb")
	cobra.CheckErr(err)
	ctx, err := ai_llm.CreateServerContext(svr, lModel, eModel)
	cobra.CheckErr(err)
	return ctx
}

// registerLlmContextPersistentFlags adds server/llm/emb/timeout flags used by getServerContext.
// Call it on each top-level command that needs LLM access (e.g. raw, server).
func applyDefaultServerFlag() {
	server := ai_llm.DefaultServer()
	if server == nil {
		return
	}
	for _, c := range []*cobra.Command{rawCmd, serverCmd} {
		flag := c.PersistentFlags().Lookup("server")
		if flag == nil {
			continue
		}
		flag.DefValue = server.Name
	}
}

func registerLlmContextPersistentFlags(c *cobra.Command) {
	c.PersistentFlags().String("server", "", "Server to use. Empty selects the default server.")
	c.PersistentFlags().String("llm", "", "Large Language Model to use.")
	c.PersistentFlags().String("emb", "", "Embeddings Model to use.")
	c.PersistentFlags().Int("timeout", ai_llm.HttpTimeoutSeconds(), "HTTP timeout in seconds.")
}

func rawDescribeFile(sc ai_llm.LlmContext, file string) (string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	prompt := "Please look at the the following code:\n\n " + string(content) + "\nPlease answer the following questions:\n\nWhat does this code do?\n\nHow many lines of code is there?\n\nHow many lines of code are familiar enough to you, so you would be able to generate similar code when asked to do so?"
	ai_util.PrintPrompt(prompt)
	return sc.Completion(prompt)
}

func init() {
	rootCmd.AddCommand(rawCmd)
	registerLlmContextPersistentFlags(rawCmd)
}
