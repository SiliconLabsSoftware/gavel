// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

var sltRecipeCmd = &cobra.Command{
	Use:   "recipe",
	Short: "Prints a recipe from the SLT install.",
	Long:  `Prints gui/recipes/<recipe>.toml from the local SLT installation directory. Defaults to full-install. With --all, prints the names of all files in gui/recipes.`,
	Run: func(cmd *cobra.Command, args []string) {
		ctx, err := requireSlt()
		cobra.CheckErr(err)

		all, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)

		if all {
			names, err := ctx.ListRecipeFileNames()
			cobra.CheckErr(err)
			fmt.Printf("%v %d recipe files:\n", _e(w_go.EmojiPointRight), len(names))
			for _, name := range names {
				fmt.Printf("%v %s\n", _e(w_go.EmojiSubtree), name)
			}
			return
		}

		recipe, err := cmd.Flags().GetString(ArgRecipe)
		cobra.CheckErr(err)
		content, err := ctx.FetchRecipe(recipe)
		cobra.CheckErr(err)
		fmt.Print(content)
	},
}

func requireSlt() (*w_dev.SltContext, error) {
	ctx, err := w_dev.SltLocate()
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, fmt.Errorf("could not find slt binary; please run `gavel slt install` to install it")
	}
	return ctx, nil
}

func init() {
	sltCmd.AddCommand(sltRecipeCmd)
	sltRecipeCmd.Flags().Bool(ArgAll, false, "Print the names of all recipe files in gui/recipes.")
	sltRecipeCmd.Flags().String(ArgRecipe, w_dev.SltDefaultRecipeName, "Recipe name to print (loads gui/recipes/<recipe>.toml).")
	sltRecipeCmd.MarkFlagsMutuallyExclusive(ArgAll, ArgRecipe)
}
