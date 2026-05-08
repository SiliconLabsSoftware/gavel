/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/spf13/cobra"
	"github.com/tidwall/gjson"
)

var rawChangeCmd = &cobra.Command{
	Use:   "change",
	Short: "Change the files according to instruction.",
	Long: `LLM will be asked to perform a change on a set of given files, according to instructions given. Files are modified in place.

Note that these commands are 'raw' commands, and do not use embeddings, they simply use the provided files as a context.`,
	Run: func(cmd *cobra.Command, args []string) {
		i, err := cmd.Flags().GetString("instruction")
		cobra.CheckErr(err)

		files := args
		if len(files) == 0 {
			cobra.CheckErr(fmt.Errorf("no files provided"))
		}

		sc := getServerContext(cmd)
		if len(files) == 1 {
			modifySingleFile(sc, files[0], i)
		} else {
			modifyMultipleFiles(sc, files, i)
		}
	},
}

func modifyMultipleFiles(sc ai_llm.LlmContext, f []string, i string) {
	response, err := ai_util.ModifyMultipleFiles(sc, f, i)
	cobra.CheckErr(err)
	answers := ai_util.ExtractResponses(response)
	for _, file := range f {
		content, err := extractSpecificFileContentFromResponse(&answers[0], file)
		cobra.CheckErr(err)
		if content == "" {
			fmt.Printf("File %s not modified, got empty content back.\n", file)
		} else {
			out, err := os.Create(file)
			cobra.CheckErr(err)
			defer out.Close()
			_, err = out.WriteString(content)
			cobra.CheckErr(err)
			fmt.Printf("File %s modified\n", file)
		}
	}
}

func modifySingleFile(sc ai_llm.LlmContext, f string, i string) {
	response, err := ai_util.ModifySingleFile(sc, f, i)
	cobra.CheckErr(err)

	answers := ai_util.ExtractResponses(response)
	for _, answer := range answers {
		if strings.Contains(answer.String(), "```") {
			out, err := os.Create(f)
			cobra.CheckErr(err)
			defer out.Close()
			content, err := extractFileContentFromResponse(&answer)
			cobra.CheckErr(err)
			_, err = out.WriteString(content)
			break
		}
	}
}

func extractSpecificFileContentFromResponse(response *gjson.Result, fileName string) (string, error) {
	var previousLine, foundFileName string
	lines := ai_util.SplitLines(response.String())
	inticks := false
	var content string
	for _, line := range lines {
		if inticks {
			if strings.HasPrefix(line, "```") {
				inticks = !inticks
				if foundFileName == fileName {
					return content, nil
				}
			} else {
				content += line + "\n"
			}
		} else {
			if strings.HasPrefix(line, "```") {
				foundFileName = previousLine
				inticks = !inticks
			}
		}
		previousLine = line
	}
	return content, nil
}

func extractFileContentFromResponse(response *gjson.Result) (string, error) {
	lines := ai_util.SplitLines(response.String())
	inticks := false
	var content string
	for _, line := range lines {
		if inticks {
			if strings.HasPrefix(line, "```") {
				inticks = !inticks
			} else {
				content += line + "\n"
			}
		} else {
			if strings.HasPrefix(line, "```") {
				inticks = !inticks
			}
		}
	}
	return content, nil
}

func init() {
	rawCmd.AddCommand(rawChangeCmd)
	rawChangeCmd.Flags().StringP("instruction", "i", "", "Instructions for how to change the file")
	rawChangeCmd.MarkFlagRequired("instruction")
}
