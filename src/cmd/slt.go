// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"os"
	"strings"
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

// gavelDefaultRemoteAlias is the remote JSON key whose value is the default update site.
const gavelDefaultRemoteAlias = "gavel-default"

// fallbackSltUpdateSiteAlias is used when --site is omitted and remote gavel-default is unavailable.
const fallbackSltUpdateSiteAlias = "unstable"

// EnvGavelSltUpdateSiteURL optionally points at a JSON map of alias → path entries.
const EnvGavelSltUpdateSiteURL = "GAVEL_SLT_UPDATE_SITE_URL"

// sltUpdateSiteAliasesTimeout caps how long we wait for the remote alias map.
const sltUpdateSiteAliasesTimeout = 5 * time.Second

var (
	remoteSltAliasesOnce sync.Once
	remoteSltAliasesErr  error
	remoteSltAliasesURL  string
)

func sltUpdateSiteAliasesURL() string {
	return strings.TrimSpace(os.Getenv(EnvGavelSltUpdateSiteURL))
}

// loadRemoteSltUpdateSiteAliases fetches additional aliases once when
// GAVEL_SLT_UPDATE_SITE_URL is set. Failure is non-fatal for callers;
// remoteSltAliasesErr is set so `slt site --all` can warn.
func loadRemoteSltUpdateSiteAliases() error {
	remoteSltAliasesOnce.Do(func() {
		remoteSltAliasesURL = sltUpdateSiteAliasesURL()
		if remoteSltAliasesURL == "" {
			return
		}
		remoteSltAliasesErr = w_pkg.LoadAdditionalUpdateSiteAliases(remoteSltAliasesURL, sltUpdateSiteAliasesTimeout)
	})
	return remoteSltAliasesErr
}

// resolvedDefaultSltUpdateSite returns the site to use when --site is omitted:
// remote "gavel-default" if present, otherwise the local fallback alias.
func resolvedDefaultSltUpdateSite() w_pkg.SltUpdateSite {
	_ = loadRemoteSltUpdateSiteAliases()
	if site, ok := w_pkg.LookupUpdateSite(gavelDefaultRemoteAlias); ok {
		return site
	}
	return w_pkg.GetUpdateSite(fallbackSltUpdateSiteAlias)
}

func sltUpdateSiteFromCmd(cmd *cobra.Command) (w_pkg.SltUpdateSite, error) {
	_ = loadRemoteSltUpdateSiteAliases()
	if !cmd.Flags().Changed(ArgSite) {
		return resolvedDefaultSltUpdateSite(), nil
	}
	siteAlias, err := cmd.Flags().GetString(ArgSite)
	if err != nil {
		return w_pkg.SltUpdateSite{}, err
	}
	return w_pkg.GetUpdateSite(siteAlias), nil
}

func addSltSiteFlag(cmd *cobra.Command) {
	cmd.Flags().String(ArgSite, "", "SLT update site alias (e.g. daily, unstable, or a custom path). When omitted, uses remote gavel-default if available.")
}

func init() {
	rootCmd.AddCommand(sltCmd)
}
