/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"
	"silabs/gavel/cmd"
)

//go:embed VERSION
var version string

//go:embed internal-configuration.json
var internalConfigurationJSON []byte

// internalConfiguration is the on-disk shape of internal-configuration.json.
type internalConfiguration struct {
	Paths    map[string]string `json:"paths"`
	LLMHosts json.RawMessage   `json:"llm_hosts"`
}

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
	var cfg internalConfiguration
	if err := json.Unmarshal(internalConfigurationJSON, &cfg); err != nil {
		return fmt.Errorf("parse internal-configuration: %w", err)
	}
	if err := ai_llm.InitServers(cfg.LLMHosts); err != nil {
		return err
	}
	w_pkg.InitPaths(cfg.Paths)
	return nil
}
