/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"fmt"
	"strings"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"

	"github.com/spf13/cobra"
)

var sltGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Gets the SLT and installs it.",
	Long:  `Downloads SLT from artifactory and installs it to ~/.silabs/.slt/`,
	Run: func(cmd *cobra.Command, args []string) {
		var ctx *w_dev.SltContext
		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			cobra.CheckErr(err)
		}
		ctx, err = w_dev.SltLocate()
		if err != nil {
			cobra.CheckErr(err)
		}

		sltUpdateSiteToUse := w_pkg.SltSiteAi
		if unstable, _ := cmd.Flags().GetBool(string(w_pkg.SltSiteUnstable)); unstable {
			sltUpdateSiteToUse = w_pkg.SltSiteUnstable
		}
		if daily, _ := cmd.Flags().GetBool(string(w_pkg.SltSiteDaily)); daily {
			sltUpdateSiteToUse = w_pkg.SltSiteDaily
		}
		if ai, _ := cmd.Flags().GetBool(string(w_pkg.SltSiteAi)); ai {
			sltUpdateSiteToUse = w_pkg.SltSiteAi
		}
		if updateSite, _ := cmd.Flags().GetString("update-site"); updateSite != "" {
			sltUpdateSiteToUse = w_pkg.SltUpdateSite(updateSite)
		}
		fmt.Printf("%v Using SLT update site: %s\n", _e(w_go.EmojiMagnifierRight), sltUpdateSiteToUse)

		if ctx != nil && !force {
			fmt.Printf("%v SLT is already installed at: %s\n", _e(w_go.EmojiCheck), ctx.BinaryLocation())
		} else {
			ctx, err = w_dev.SltGet(sltUpdateSiteToUse)
			cobra.CheckErr(err)
			fmt.Printf("%v SLT installed to: %s\n", _e(w_go.EmojiCheck), ctx.BinaryLocation())
		}

		sltVersion, err := ctx.RunAndPrintVersion()
		if err != nil {
			cobra.CheckErr(err)
		}
		fmt.Printf("%v %s\n", _e(w_go.EmojiMagnifierRight), strings.TrimSpace(sltVersion))
	},
}

func init() {
	sltCmd.AddCommand(sltGetCmd)
	sltGetCmd.Flags().BoolP("force", "f", false, "Force installation even if SLT is already installed.")
	sltGetCmd.Flags().Bool(string(w_pkg.SltSiteAi), false, "Use AI Enabled SDK slt update site.")
	sltGetCmd.Flags().Bool(string(w_pkg.SltSiteDaily), false, "Use daily slt update site.")
	sltGetCmd.Flags().Bool(string(w_pkg.SltSiteUnstable), false, "Use unstable slt update site.")
	sltGetCmd.Flags().String("update-site", "", "Use a custom slt update site. Overrides --daily and --unstable.")
	sltGetCmd.MarkFlagsMutuallyExclusive("update-site", string(w_pkg.SltSiteDaily), string(w_pkg.SltSiteUnstable))
}
