/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package dev

import (
	"silabs/wing/w_dev"
)

func RunGavel() (string, error) {
	return w_dev.RunGoProgramFromSourceDirectory("../src", "")
}
