/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"os"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
	"github.com/tidwall/gjson"
)

var rawCmd = &cobra.Command{
	Use:   "raw",
	Short: "Commands that do not use git repo boundaries",
	Long: `These commands are called 'raw' commands, because they don't use any local state.

Any command under the 'raw' category will:
  - not be aware or respect any git repo boundaries.
  - not use any repository-local precalculated embedding caches (for example those used by gasp under .gasp/).`,
}

func getServerContext(cmd *cobra.Command) ai_llm.LlmContext {
	timeout, err := cmd.Flags().GetInt("timeout")
	cobra.CheckErr(err)
	ai_llm.SetHttpTimeoutSeconds(timeout)
	svr, err := cmd.Flags().GetString("server")
	cobra.CheckErr(err)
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
func registerLlmContextPersistentFlags(c *cobra.Command) {
	c.PersistentFlags().String("server", ai_llm.DefaultServer().Name, "Server to use.")
	c.PersistentFlags().String("llm", "", "Large Language Model to use.")
	c.PersistentFlags().String("emb", "", "Embeddings Model to use.")
	c.PersistentFlags().Int("timeout", ai_llm.HttpTimeoutSeconds(), "HTTP timeout in seconds.")
}

func rawAskCompletion(sc ai_llm.LlmContext, prompt string) (*gjson.Result, error) {
	return sc.Completion(prompt)
}

func rawDescribeFile(sc ai_llm.LlmContext, file string) (*gjson.Result, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	prompt := "Please look at the the following code:\n\n " + string(content) + "\nPlease answer the following questions:\n\nWhat does this code do?\n\nHow many lines of code is there?\n\nHow many lines of code are familiar enough to you, so you would be able to generate similar code when asked to do so?"
	ai_util.PrintPrompt(prompt)
	return sc.Completion(prompt)
}

func init() {
	rootCmd.AddCommand(rawCmd)
	registerLlmContextPersistentFlags(rawCmd)
}
