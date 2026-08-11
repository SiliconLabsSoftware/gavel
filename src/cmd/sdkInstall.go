/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

const aiSdkInstallTomlFileName = "ai-sdk-install-temp.toml"

var sdkInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Installs SDK packages using the local full-install recipe via SLT.",
	Long:  `Reads gui/recipes/full-install.toml from the local SLT install, writes it to ai-sdk-install-temp.toml, and installs via SLT.`,
	Run: func(cmd *cobra.Command, args []string) {
		content, err := fetchFullInstallRecipe()
		cobra.CheckErr(err)

		err = os.WriteFile(aiSdkInstallTomlFileName, []byte(content), 0644)
		cobra.CheckErr(err)
		fmt.Printf("%v Wrote %s\n", _e(w_go.EmojiCheck), aiSdkInstallTomlFileName)

		ctx, err := w_dev.SltLocate()
		cobra.CheckErr(err)

		_, err = ctx.InstallRecipe(aiSdkInstallTomlFileName)
		cobra.CheckErr(err)
	},
}

func init() {
	sdkCmd.AddCommand(sdkInstallCmd)
}
