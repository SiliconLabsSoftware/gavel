// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"silabs/gavel/cmd"
)

//go:embed VERSION
var version string

//go:embed ai-configuration.json
var aiConfigurationJSON []byte

func main() {
	if err := initInternalRegistries(); err != nil {
		fmt.Fprintf(os.Stderr, "internal init: %v\n", err)
		os.Exit(1)
	}
	cmd.SetVersion(GavelVersion())
	cmd.Execute()
}

func GavelVersion() string {
	return strings.TrimSpace(version)
}

// initInternalRegistries loads Silicon Labs LLM servers and package path URLs
// from ai-configuration.json (same role as silabs-internal-go's InternalInit).
func initInternalRegistries() error {
	return ai_util.InitConfiguration(aiConfigurationJSON)
}
