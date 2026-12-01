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

//go:embed silabs-servers.json
var silabsServersJSON []byte

//go:embed paths.json
var pathsJSON []byte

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
	if err := ai_llm.InitServers(silabsServersJSON); err != nil {
		return err
	}
	var paths map[string]string
	if err := json.Unmarshal(pathsJSON, &paths); err != nil {
		return fmt.Errorf("parse paths: %w", err)
	}
	w_pkg.InitPaths(paths)
	return nil
}
