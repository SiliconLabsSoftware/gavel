/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/SiliconLabsInternal/silabs-internal-go/sl_internal"
	"silabs/gavel/cmd"
)

// We stick the version from the VERSIO file into this variable
//
//go:embed VERSION
var version string

func main() {
	if err := sl_internal.InternalInit(); err != nil {
		fmt.Fprintf(os.Stderr, "internal init: %v\n", err)
		os.Exit(1)
	}
	cmd.SetVersion(GavelVersion())
	cmd.Execute()
}

func GavelVersion() string {
	return strings.TrimSpace(version)
}
