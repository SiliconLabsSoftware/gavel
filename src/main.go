/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package main

import (
	_ "embed"
	"silabs/gavel/cmd"
	"strings"
)

// We stick the version from the VERSIO file into this variable
//
//go:embed VERSION
var version string

func main() {
	cmd.SetVersion(GavelVersion())
	cmd.Execute()
}

func GavelVersion() string {
	return strings.TrimSpace(version)
}
