// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/spf13/cobra"
)

var rawDistanceCmd = &cobra.Command{
	Use:   "distance",
	Short: "Computes a distance between two concepts.",
	Long:  `Taking in two context, it calculates the distance between their embeddings vectors.`,
	Run: func(cmd *cobra.Command, args []string) {
		sc := getServerContext(cmd)

		first, err := cmd.Flags().GetString("first")
		cobra.CheckErr(err)
		second, err := cmd.Flags().GetString("second")
		cobra.CheckErr(err)

		emb1, err := sc.Embeddings(first)
		cobra.CheckErr(err)
		emb2, err := sc.Embeddings(second)
		cobra.CheckErr(err)

		distance, err := ai_llm.EuclideanDistance(emb1, emb2)
		cobra.CheckErr(err)

		fmt.Printf("Distance: %f\n", distance)

	},
}

func init() {
	rawCmd.AddCommand(rawDistanceCmd)
	rawDistanceCmd.Flags().StringP("first", "x", "", "First concept to compare.")
	rawDistanceCmd.Flags().StringP("second", "y", "", "Second concept to compare.")
	rawDistanceCmd.MarkFlagRequired("first")
	rawDistanceCmd.MarkFlagRequired("second")
}
