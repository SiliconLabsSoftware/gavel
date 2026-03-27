/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/SiliconLabsSoftware/sdm/client-go/w_api"

	"github.com/SiliconLabsSoftware/util-go/w_dev"

	"github.com/spf13/cobra"
)

var distCmd = &cobra.Command{
	Use:   "dist",
	Short: "Creates a distribution package for all platforms.",
	Long: `This command creates a dist/ directory
and puts packages for all platforms into that directory.`,
	Run: func(cmd *cobra.Command, args []string) {
		version := GavelVersion()
		desc := "GAVEL - GenAi Validation and Evalution of Lllms"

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
				Name:        "GAVEL",
				Os:          exe.Os,
				Arch:        exe.Arch,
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
	},
}

func init() {
	rootCmd.AddCommand(distCmd)
}
