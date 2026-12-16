// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
)

var rawDescribeCmd = &cobra.Command{
	Use:   "describe",
	Short: "Describes a file",
	Long:  `Look at the file content passed as an argument, and describe the contents.`,
	Run: func(cmd *cobra.Command, args []string) {
		f, err := cmd.Flags().GetString("file")
		cobra.CheckErr(err)
		sc := getServerContext(cmd)
		answer, err := rawDescribeFile(sc, f)
		cobra.CheckErr(err)
		ai_util.PrintResponse(sc, answer)
	},
}

func init() {
	rawCmd.AddCommand(rawDescribeCmd)
	rawDescribeCmd.Flags().StringP("file", "f", "", "File to describe")
	rawDescribeCmd.MarkFlagRequired("file")
}
