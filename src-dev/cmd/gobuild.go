// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"

	"github.com/SiliconLabsSoftware/util-go/w_dev"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

// buildGavel runs `go build` in the main module (repo root) and copies the
// binary into distDir. Unlike w_dev.BuildGoProgramInSourceDirectory, this uses
// an absolute module directory so it works when gavel-dev's cwd is src-dev/.
func buildGavel(version, goos, goarch string) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	dd, err := w_dev.GetLocalPath(distDir)
	if err != nil {
		return "", err
	}
	if err := w_go.EnsureDirectory(dd); err != nil {
		return "", err
	}

	localOnly := goos == "" || goarch == ""
	postfix := ""
	if goos == "windows" {
		postfix = ".exe"
	}

	var destFile string
	if localOnly {
		destFile = path.Join(dd, fmt.Sprintf("gavel-%s%s", version, postfix))
		fmt.Printf("%v  Building 'gavel' in %v for local platform => %s\n", w_go.EmojiTool.Emoji(false), root, destFile)
	} else {
		destFile = path.Join(dd, fmt.Sprintf("gavel-%s-%s-%s%s", goos, goarch, version, postfix))
		fmt.Printf("%v  Building 'gavel' in %v for os=%s arch=%s => %s\n", w_go.EmojiTool.Emoji(false), root, goos, goarch, destFile)
	}

	built := filepath.Join(root, "gavel"+postfix)
	cmd := exec.Command("go", "build", "-o", built)
	cmd.Dir = root
	cmd.Env = os.Environ()
	if !localOnly {
		cmd.Env = append(cmd.Env, "GOOS="+goos, "GOARCH="+goarch)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", err
	}
	if err := w_go.CopyFile(built, destFile); err != nil {
		return "", err
	}
	return destFile, nil
}

func buildGavelAllPlatforms(version string) ([]w_dev.Executable, error) {
	var exeFiles []w_dev.Executable
	for _, goos := range []string{"linux", "darwin", "windows"} {
		for _, arch := range []string{"amd64", "arm64"} {
			exeFile, err := buildGavel(version, goos, arch)
			exeFiles = append(exeFiles, w_dev.Executable{
				Os:         goos,
				Arch:       arch,
				BinaryFile: exeFile,
			})
			if err != nil {
				return exeFiles, err
			}
		}
	}
	return exeFiles, nil
}
