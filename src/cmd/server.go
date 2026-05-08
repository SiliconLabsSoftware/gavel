/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Access server-related information",
	Long:  `Using subcommands under this, allows you to access certain server-based information.`,
}

func serverPrintModelList(sc ai_llm.LlmContext) {
	result, err := sc.RawApi("GET", "/models", nil)
	cobra.CheckErr(err)
	res := result.Get("data.#.id")
	if len(res.Array()) == 0 {
		fmt.Printf("=======> RAW Answer from server '%s':\n\n%v\n\n<=======\n",
			sc.ServerUrl(""), result.Get("@pretty:{\"sortKeys\":true}"))
	} else {
		fmt.Printf("Model count: %d\n", len(res.Array()))
		for _, model := range res.Array() {
			fmt.Printf("   - %s\n", model.String())
		}
	}
}

func serverPrintModelInfo(sc ai_llm.LlmContext) {
	response, err := sc.RawApi("GET", "/model/info", nil)
	cobra.CheckErr(err)
	fmt.Printf("Model info:\n %v\n", response.Get("@pretty:{\"sortKeys\":true}"))
}

func serverPrintModelGroups(sc ai_llm.LlmContext) {
	response, err := sc.RawApi("GET", "/model_group/info", nil)
	cobra.CheckErr(err)
	fmt.Printf("Model group info:\n %v\n", response.Get("@pretty:{\"sortKeys\":true}"))
}

func serverPrintKeyInfo(sc ai_llm.LlmContext) {
	result, err := sc.RawApi("GET", "/key/info", nil)
	cobra.CheckErr(err)
	fmt.Printf("Key info:\n %v\n", result.Get("@pretty:{\"sortKeys\":true}"))
}

func init() {
	rootCmd.AddCommand(serverCmd)
	registerLlmContextPersistentFlags(serverCmd)
}
