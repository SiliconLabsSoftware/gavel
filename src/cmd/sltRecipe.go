/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

const (
	recipesRelDir            = "gui/recipes"
	defaultRecipeName        = "full-install"
	fullInstallRecipeRelPath = recipesRelDir + "/" + defaultRecipeName + ".toml"
)

var sltRecipeCmd = &cobra.Command{
	Use:   "recipe",
	Short: "Prints a recipe from the SLT install.",
	Long:  `Prints gui/recipes/<recipe>.toml from the local SLT installation directory. Defaults to full-install. With --all, prints the names of all files in gui/recipes.`,
	Run: func(cmd *cobra.Command, args []string) {
		all, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)

		if all {
			names, err := listRecipeFileNames()
			cobra.CheckErr(err)
			fmt.Printf("%v %d recipe files:\n", _e(w_go.EmojiPointRight), len(names))
			for _, name := range names {
				fmt.Printf("%v %s\n", _e(w_go.EmojiSubtree), name)
			}
			return
		}

		recipe, err := cmd.Flags().GetString(ArgRecipe)
		cobra.CheckErr(err)
		content, err := fetchRecipe(recipe)
		cobra.CheckErr(err)
		fmt.Print(content)
	},
}

func sltInstallDir() (string, error) {
	ctx, err := w_dev.SltLocate()
	if err != nil {
		return "", err
	}
	if ctx == nil {
		return "", fmt.Errorf("could not find slt binary; please run `gavel slt install` to install it")
	}
	return filepath.Dir(ctx.BinaryLocation()), nil
}

func fetchRecipe(recipeName string) (string, error) {
	installDir, err := sltInstallDir()
	if err != nil {
		return "", err
	}

	recipeFile := filepath.Join(installDir, recipesRelDir, recipeName+".toml")
	content, err := os.ReadFile(recipeFile)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", recipeFile, err)
	}
	return string(content), nil
}

func fetchFullInstallRecipe() (string, error) {
	return fetchRecipe(defaultRecipeName)
}

func listRecipeFileNames() ([]string, error) {
	installDir, err := sltInstallDir()
	if err != nil {
		return nil, err
	}

	recipesDir := filepath.Join(installDir, recipesRelDir)
	entries, err := os.ReadDir(recipesDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", recipesDir, err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func init() {
	sltCmd.AddCommand(sltRecipeCmd)
	sltRecipeCmd.Flags().Bool(ArgAll, false, "Print the names of all recipe files in gui/recipes.")
	sltRecipeCmd.Flags().String(ArgRecipe, defaultRecipeName, "Recipe name to print (loads gui/recipes/<recipe>.toml).")
	sltRecipeCmd.MarkFlagsMutuallyExclusive(ArgAll, ArgRecipe)
}
