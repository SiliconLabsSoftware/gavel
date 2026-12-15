// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/SiliconLabsSoftware/gavel/benchmark"
	"os"
	"path/filepath"
	"time"

	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var resultListCmd = &cobra.Command{
	Use:   "list",
	Short: "Aggregate and print totals from all result JSON files in a directory.",
	Long:  `Reads all JSON result files in the result directory, combines totals, and prints total duration, total number of tests, and average grade.`,
	Run: func(cmd *cobra.Command, args []string) {
		dir, err := cmd.Flags().GetString(ArgLocalResultDir)
		cobra.CheckErr(err)

		entries, err := os.ReadDir(dir)
		if err != nil {
			fmt.Printf("%s  No results found.\n", _e(w_go.EmojiWarning))
			return
		}

		var totalDurationNs int64
		var totalTests int
		var weightedScoreSum float64
		var filesRead int

		fmt.Printf("%v Summarizing result files:\n", _e(w_go.EmojiRocket))
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := filepath.Ext(e.Name())
			if ext != ".json" {
				continue
			}
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				cobra.CheckErr(fmt.Errorf("read %q: %w", path, err))
			}
			var sr benchmark.SuiteResult
			if err := json.Unmarshal(data, &sr); err != nil {
				cobra.CheckErr(fmt.Errorf("decode %q: %w", path, err))
			}
			if sr.Summary.AggregateAgentStatistics != nil {
				totalDurationNs += sr.Summary.AggregateAgentStatistics.Duration().Nanoseconds()
			}
			totalTests += sr.Summary.TotalBenchmarks
			weightedScoreSum += sr.Summary.AverageScore
			filesRead++
			var fl string
			if sr.FeatureLevel > 0 {
				fl = fmt.Sprintf(" [fl %d]", sr.FeatureLevel)
			} else {
				fl = ""
			}
			if sr.Summary.AggregateAgentStatistics == nil {
				fmt.Printf("  %v %s: %d tests, avg grade %.2f %s\n", _e(w_go.EmojiSubtree), e.Name(), sr.Summary.TotalBenchmarks, sr.Summary.AverageScore, fl)
			} else {
				fmt.Printf("  %v %s: %d tests, %dms, avg grade %.2f %s\n", _e(w_go.EmojiSubtree), e.Name(), sr.Summary.TotalBenchmarks, sr.Summary.AggregateAgentStatistics.Duration().Milliseconds(), sr.Summary.AverageScore, fl)
			}
		}

		if filesRead == 0 {
			fmt.Printf("%s  No results found.\n", _e(w_go.EmojiWarning))
			return
		}

		avgGrade := 0.0
		if totalTests > 0 {
			avgGrade = weightedScoreSum / float64(totalTests)
		}

		fmt.Println("---")
		var totalDuration time.Duration = time.Duration(totalDurationNs)
		fmt.Printf("%v Total duration: %dms, total tests: %d, average grade: %.2f\n", _e(w_go.EmojiTrophy), totalDuration.Milliseconds(), totalTests, avgGrade)
	},
}

func init() {
	resultCmd.AddCommand(resultListCmd)
	resultListCmd.Flags().StringP(ArgLocalResultDir, "d", "result", "Local directory containing result files to summarize")
}
