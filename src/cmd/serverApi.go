/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
)

var serverAPICmd = &cobra.Command{
	Use:   "api",
	Short: "Raw API call",
	Long:  `Use this for the raw API call.`,
	Run: func(cmd *cobra.Command, args []string) {
		method, err := cmd.Flags().GetString("method")
		cobra.CheckErr(err)
		uri, err := cmd.Flags().GetString("uri")
		cobra.CheckErr(err)
		input, err := cmd.Flags().GetString("input")
		cobra.CheckErr(err)

		sc := getServerContext(cmd)

		result, err := sc.RawApi(method, uri, []byte(input))
		cobra.CheckErr(err)

		ai_util.PrintResponse(sc, result, true)
	},
}

func init() {
	serverCmd.AddCommand(serverAPICmd)
	serverAPICmd.Flags().StringP("method", "m", "GET", "Method to use.")
	serverAPICmd.Flags().StringP("uri", "u", "/models", "URI to use.")
	serverAPICmd.Flags().StringP("input", "i", "", "Input to send.")
	serverAPICmd.MarkFlagRequired("uri")
}
