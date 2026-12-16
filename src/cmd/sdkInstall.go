// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"

	"github.com/spf13/cobra"
)

const aiSdkInstallTomlFileName = "ai-sdk-install-temp.toml"

var sdkInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Installs SDK packages using the local full-install recipe via SLT.",
	Long:  `Reads gui/recipes/full-install.toml from the local SLT install, writes it to ai-sdk-install-temp.toml, configures SLT for the selected update site, and installs via SLT. If SLT is missing, it is installed first from the same update site. If an existing SLT install was taken from a different update site, the command aborts.`,
	Run: func(cmd *cobra.Command, args []string) {
		sltUpdateSiteToUse, err := sltUpdateSiteFromCmd(cmd)
		cobra.CheckErr(err)
		fmt.Printf("%v Using SLT update site: %s (%s)\n", _e(w_go.EmojiMagnifierRight), sltUpdateSiteToUse.Alias, sltUpdateSiteToUse.Path)

		ctx, err := ensureSltForSdkInstall(sltUpdateSiteToUse)
		cobra.CheckErr(err)

		content, err := ctx.FetchFullInstallRecipe()
		cobra.CheckErr(err)

		err = os.WriteFile(aiSdkInstallTomlFileName, []byte(content), 0644)
		cobra.CheckErr(err)
		fmt.Printf("%v Wrote %s\n", _e(w_go.EmojiCheck), aiSdkInstallTomlFileName)

		err = ctx.SltConfigure(sltUpdateSiteToUse)
		cobra.CheckErr(err)

		_, err = ctx.InstallRecipe(aiSdkInstallTomlFileName)
		cobra.CheckErr(err)
	},
}

// ensureSltForSdkInstall returns an SLT context for the selected update site.
// Missing SLT is installed from that site. An existing install must match via slt-info.json.
func ensureSltForSdkInstall(updateSite w_pkg.SltUpdateSite) (*w_dev.SltContext, error) {
	ctx, err := w_dev.SltLocate()
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return w_dev.SltGet(updateSite)
	}

	info, err := ctx.ReadInstallInfo()
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("%v WARNING: slt-info.json not found; cannot verify that the SLT install matches update site %q. Delete ~/.silabs/.slt or reinstall with `gavel slt install --force --site %s`\n",
				_e(w_go.EmojiWarning), updateSite.Path, updateSite.Path)
			return nil, fmt.Errorf("SLT install site could not be verified")
		}
		return nil, err
	}
	if info.UpdateSite != updateSite.Path {
		fmt.Printf("%v WARNING: SLT installation site %q does not match the SDK update site %q. Delete ~/.silabs/.slt or reinstall with `gavel slt install --force --site %s`\n",
			_e(w_go.EmojiWarning), info.UpdateSite, updateSite.Path, updateSite.Path)
		return nil, fmt.Errorf("SLT installation site does not match the SDK update site")
	}
	return ctx, nil
}

func init() {
	sdkCmd.AddCommand(sdkInstallCmd)
	addSltSiteFlag(sdkInstallCmd)
}
