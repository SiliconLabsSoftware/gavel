/*
Copyright © 2026 Silicon Labs - Timotej Ecimovic <timotej.ecimovic@silabs.com>
*/
package dev

import (
	"fmt"
	"os"
	"os/exec"
	"path"
)

func BuildGavel() (string, error) {
	cmd := exec.Command("go", "build")
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cmd.Dir = path.Join(wd, "..", "src")
	return RunCommand(cmd)
}

func RunGavelWithArg(arg string) (string, error) {
	var cmd *exec.Cmd
	if len(arg) > 0 {
		cmd = exec.Command("go", "run", ".", arg)
	} else {
		cmd = exec.Command("go", "run", ".")
	}

	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cmd.Dir = path.Join(wd, "..", "src")
	return RunCommand(cmd)
}

func RunGavel() (string, error) {
	return RunGavelWithArg("")
}

func SelfcheckGavel() (string, error) {
	return RunGavelWithArg("selfcheck")
}

func RunCommand(cmd *exec.Cmd) (string, error) {
	out, err := cmd.CombinedOutput()
	s := string(out)
	fmt.Print(s)
	return s, err
}
