// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"

	"github.com/SiliconLabsSoftware/util-go/w_go"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"

	"github.com/spf13/cobra"
)

var sltSiteCmd = &cobra.Command{
	Use:   "site",
	Short: "Prints the SLT update site path in use.",
	Long:  `Prints the Path of the SLT update site that would be used by default (or the one selected via --site). If the Alias differs from the Path, the Alias is printed as well. With --all, prints the default site and all known aliases.`,
	Run: func(cmd *cobra.Command, args []string) {
		all, err := cmd.Flags().GetBool(ArgAll)
		cobra.CheckErr(err)

		if all {
			printAllSltUpdateSites()
			return
		}

		sltUpdateSiteToUse, err := sltUpdateSiteFromCmd(cmd)
		cobra.CheckErr(err)
		fmt.Println(sltUpdateSiteToUse.Path)
		if sltUpdateSiteToUse.Alias != sltUpdateSiteToUse.Path {
			fmt.Printf("Alias: %s\n", sltUpdateSiteToUse.Alias)
		}
	},
}

func printAllSltUpdateSites() {
	loadErr := loadRemoteSltUpdateSiteAliases()

	fmt.Printf("%v Available update site aliases:\n", _e(w_go.EmojiPointRight))
	defaultSite := resolvedDefaultSltUpdateSite()
	fmt.Printf("  %v <default>   %v %s\n", _e(w_go.EmojiSubtree), _e(w_go.EmojiArrowRight), defaultSite.Path)
	for _, site := range w_pkg.KnownUpdateSites() {
		fmt.Printf("  %v %s %v %s\n", _e(w_go.EmojiSubtree), site.Alias, _e(w_go.EmojiArrowRight), site.Path)
	}
	for _, site := range w_pkg.AdditionalUpdateSites() {
		fmt.Printf("  %v %s %v %s\n", _e(w_go.EmojiSubtree), site.Alias, _e(w_go.EmojiArrowRight), site.Path)
	}
	if remoteSltAliasesURL == "" {
		fmt.Printf("%v No remote alias map configured (set %s to enable)\n", _e(w_go.EmojiMagnifierRight), EnvGavelSltUpdateSiteURL)
	} else if loadErr != nil {
		fmt.Printf("%v WARNING: %s could not be accessed\n", _e(w_go.EmojiWarning), remoteSltAliasesURL)
	}
}

func init() {
	sltCmd.AddCommand(sltSiteCmd)
	addSltSiteFlag(sltSiteCmd)
	sltSiteCmd.Flags().Bool(ArgAll, false, "Print the default site and all known update site aliases.")
}
