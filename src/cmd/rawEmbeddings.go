// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"os"

	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
)

var rawEmbeddingsCmd = &cobra.Command{
	Use:   "embeddings",
	Short: "Create embeddings from an embeddings model.",
	Long:  `Sending a file or a text content, this will create embeddings for the content.`,
	Run: func(cmd *cobra.Command, args []string) {
		question, err := cmd.Flags().GetString("question")
		cobra.CheckErr(err)
		file, err := cmd.Flags().GetString("file")
		cobra.CheckErr(err)

		sc := getServerContext(cmd)
		if question != "" {
			response, err := sc.Embeddings(question)
			cobra.CheckErr(err)
			ai_util.PrintEmbeddings(sc, response)
		} else {
			content, err := os.ReadFile(file)
			cobra.CheckErr(err)
			response, err := sc.Embeddings(string(content))
			cobra.CheckErr(err)
			ai_util.PrintEmbeddings(sc, response)
		}
	},
}

func init() {
	rawCmd.AddCommand(rawEmbeddingsCmd)
	rawEmbeddingsCmd.Flags().String("question", "", "Text to embed.")
	rawEmbeddingsCmd.Flags().StringP("file", "f", "", "File whose contents to embed")
	rawEmbeddingsCmd.MarkFlagsMutuallyExclusive("question", "file")
	rawEmbeddingsCmd.MarkFlagsOneRequired("question", "file")
}
