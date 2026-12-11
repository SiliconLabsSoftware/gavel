/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SiliconLabsSoftware/sdm/client-go/w_api"

	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

var distCmd = &cobra.Command{
	Use:   "dist",
	Short: "Creates a distribution package for all platforms.",
	Long: `This command creates a dist/ directory
and puts packages for all platforms into that directory.
It also copies the same release artifacts into release-assets/
for GitHub release uploads.`,
	Run: func(cmd *cobra.Command, args []string) {
		version := GavelVersion()
		desc := "GAVEL - Genai Agent Validation and Evaluation Laboratory"

		// First build all the platforms.
		executables, err := w_dev.BuildGoProgramInSourceDirectoryForAllPlatforms("gavel", "../src", version, "../dist")
		cobra.CheckErr(err)

		var packages []*w_api.WingPackage

		// Create zips out of these.
		for _, exe := range executables {
			output, err := w_dev.CreateZipFileOutOfExecutable(exe, "gavel", version)
			cobra.CheckErr(err)
			fmt.Printf("Created archive %s\n", output)
			cobra.CheckErr(os.Remove(exe.BinaryFile))

			packages = append(packages, &w_api.WingPackage{
				Id:          "gavel",
				Name:        "Gavel, the GenAI evaluation suite",
				Os:          exe.Os,
				Arch:        exe.Arch,
				Dir:         ".",
				Path:        ".",
				Version:     version,
				Url:         filepath.Base(output),
				ForceClean:  true,
				Description: desc,
			})
		}

		site := w_api.WingSite{
			Id:           "gavel",
			Description:  desc,
			FeatureLevel: 0,
			Packages:     packages,
		}

		siteJSON, err := json.MarshalIndent(site, "", "  ")
		cobra.CheckErr(err)

		distDir, err := w_dev.GetLocalPath("../dist")
		cobra.CheckErr(err)
		sitePath := filepath.Join(distDir, "site.json")
		cobra.CheckErr(os.WriteFile(sitePath, siteJSON, 0644))
		fmt.Printf("Wrote %s\n", sitePath)

		distro := w_api.WingDistro{
			Id:           "gavel",
			FeatureLevel: 0,
			Description:  desc,
			Sites: []*w_api.WingSiteInfo{
				{
					Id:           "gavel",
					Description:  desc,
					FeatureLevel: 0,
					Availability: "internal",
					Url:          "site.json",
				},
			},
		}
		distroJSON, err := json.MarshalIndent(distro, "", "  ")
		cobra.CheckErr(err)
		distroPath := filepath.Join(distDir, "distro.json")
		cobra.CheckErr(os.WriteFile(distroPath, distroJSON, 0644))
		fmt.Printf("Wrote %s\n", distroPath)

		cobra.CheckErr(pruneDistToReleaseArtifacts(distDir))
		cobra.CheckErr(copyDistToReleaseAssets(distDir))
	},
}

// pruneDistToReleaseArtifacts removes everything under distDir except *.zip,
// distro.json, and site.json (e.g. unpacked binaries left from older runs).
func pruneDistToReleaseArtifacts(distDir string) error {
	entries, err := os.ReadDir(distDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := e.Name()
		if name == "distro.json" || name == "site.json" {
			continue
		}
		if strings.EqualFold(filepath.Ext(name), ".zip") {
			continue
		}
		p := filepath.Join(distDir, name)
		if e.IsDir() {
			if err := os.RemoveAll(p); err != nil {
				return err
			}
			continue
		}
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}

// copyDistToReleaseAssets replaces ../release-assets with a fresh copy of distDir.
func copyDistToReleaseAssets(distDir string) error {
	releaseAssetsDir, err := w_dev.GetLocalPath("../release-assets")
	if err != nil {
		return err
	}
	if err := os.RemoveAll(releaseAssetsDir); err != nil {
		return err
	}
	if err := os.MkdirAll(releaseAssetsDir, 0o755); err != nil {
		return err
	}
	if err := os.CopyFS(releaseAssetsDir, os.DirFS(distDir)); err != nil {
		return err
	}
	fmt.Printf("Copied release artifacts to %s\n", releaseAssetsDir)
	return nil
}

func init() {
	rootCmd.AddCommand(distCmd)
}
