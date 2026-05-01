/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"

	"github.com/spf13/cobra"
)

//go:embed ai-sdk-install.toml
var aiSdkInstallToml string

const aiSdkInstallTomlFileName = "ai-sdk-install-temp.toml"

var sltInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Write the embedded Simplicity Installer recipe to ai-sdk-install.toml.",
	Run: func(cmd *cobra.Command, args []string) {
		err := os.WriteFile(aiSdkInstallTomlFileName, []byte(aiSdkInstallToml), 0644)
		cobra.CheckErr(err)
		fmt.Printf("%v Wrote %s\n", _e(w_go.EmojiCheck), aiSdkInstallTomlFileName)

		ctx, err := w_dev.SltLocate()
		cobra.CheckErr(err)

		_, err = ctx.InstallRecipe(aiSdkInstallTomlFileName)
		cobra.CheckErr(err)
	},
}

func init() {
	sltCmd.AddCommand(sltInstallCmd)
}
