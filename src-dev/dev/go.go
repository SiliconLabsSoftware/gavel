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

func RunGavel() (string, error) {
	cmd := exec.Command("go", "run", ".")
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cmd.Dir = path.Join(wd, "..", "src")
	return RunCommand(cmd)
}

func RunCommand(cmd *exec.Cmd) (string, error) {
	out, err := cmd.CombinedOutput()
	s := string(out)
	fmt.Print(s)
	return s, err
}
