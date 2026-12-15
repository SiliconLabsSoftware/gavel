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

//go:embed internal-configuration.json
var internalConfigurationJSON []byte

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
// that used to come from silabs-internal-go's InternalInit.
func initInternalRegistries() error {
	return ai_util.InitConfiguration(internalConfigurationJSON)
}
