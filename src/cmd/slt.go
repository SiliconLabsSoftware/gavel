/*
Copyright © 2026 Silicon Labs
*/
package cmd

import (
	"sync"
	"time"

	"github.com/SiliconLabsSoftware/util-go/w_pkg"

	"github.com/spf13/cobra"
)

// sltCmd represents the slt command
var sltCmd = &cobra.Command{
	Use:   "slt",
	Short: "Various SLT commands.",
	Long:  `Use these commands to interact with the SLT.`,
}

// defaultSltUpdateSiteAlias is used when --site is omitted on commands that take it.
const defaultSltUpdateSiteAlias = "internal/sts-6.2.2"

// sltUpdateSiteAliasesURL is the remote JSON map of additional alias → path entries.
const sltUpdateSiteAliasesURL = "https://artifactory.silabs.net/artifactory/sw-arch-generic-tools/update-site.json"

// sltUpdateSiteAliasesTimeout caps how long we wait for the remote alias map.
const sltUpdateSiteAliasesTimeout = 10 * time.Second

var (
	remoteSltAliasesOnce sync.Once
	remoteSltAliasesErr  error
)

// loadRemoteSltUpdateSiteAliases fetches additional aliases once. Failure is non-fatal for
// callers; remoteSltAliasesErr is set so `slt site --all` can warn.
func loadRemoteSltUpdateSiteAliases() error {
	remoteSltAliasesOnce.Do(func() {
		remoteSltAliasesErr = w_pkg.LoadAdditionalUpdateSiteAliases(sltUpdateSiteAliasesURL, sltUpdateSiteAliasesTimeout)
	})
	return remoteSltAliasesErr
}

func sltUpdateSiteFromCmd(cmd *cobra.Command) (w_pkg.SltUpdateSite, error) {
	_ = loadRemoteSltUpdateSiteAliases()
	siteAlias, err := cmd.Flags().GetString(ArgSite)
	if err != nil {
		return w_pkg.SltUpdateSite{}, err
	}
	return w_pkg.GetUpdateSite(siteAlias), nil
}

func addSltSiteFlag(cmd *cobra.Command) {
	cmd.Flags().String(ArgSite, defaultSltUpdateSiteAlias, "SLT update site alias (e.g. ai, daily, unstable, or a custom path).")
}

func init() {
	rootCmd.AddCommand(sltCmd)
}
