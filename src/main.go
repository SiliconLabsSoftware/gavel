// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SiliconLabsSoftware/ai-go/ai_util"
	"github.com/SiliconLabsSoftware/gavel/cmd"
	"github.com/SiliconLabsSoftware/util-go/w_go"
)

//go:embed VERSION
var version string

// EnvGavelAIConfigurationURL optionally points at a remote ai-configuration.json.
// When unset (and --local is not forced), only the local backup file is used.
const EnvGavelAIConfigurationURL = "GAVEL_AI_CONFIGURATION_URL"

const aiConfigurationTimeout = 5 * time.Second

// preferLocalAiConfiguration skips any remote fetch when true (--local).
var preferLocalAiConfiguration bool

// aiConfigurationURLOverride is used by tests; nil means read the environment.
var aiConfigurationURLOverride *string

// aiConfigurationPathOverride redirects the local backup path in tests.
var aiConfigurationPathOverride string

func main() {
	preferLocalAiConfiguration = preferLocalAiConfigurationFromArgs(os.Args[1:])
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

// preferLocalAiConfigurationFromArgs detects global --local before cobra runs,
// because AI configuration is loaded at process start.
func preferLocalAiConfigurationFromArgs(args []string) bool {
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "--local" {
			return true
		}
		if strings.HasPrefix(a, "--local=") {
			v := strings.TrimPrefix(a, "--local=")
			return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "t")
		}
	}
	return false
}

func resolvedAiConfigurationURL() string {
	if aiConfigurationURLOverride != nil {
		return *aiConfigurationURLOverride
	}
	return strings.TrimSpace(os.Getenv(EnvGavelAIConfigurationURL))
}

// initInternalRegistries loads LLM servers and package path URLs from
// ai-configuration.json (optional remote URL, else local backup).
func initInternalRegistries() error {
	data, err := loadAiConfiguration()
	if err != nil {
		return err
	}
	return ai_util.InitConfiguration(data)
}

func localAiConfigurationPath() (string, error) {
	if aiConfigurationPathOverride != "" {
		return aiConfigurationPathOverride, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".silabs", "gavel", "ai-configuration.json"), nil
}

// loadAiConfiguration prefers GAVEL_AI_CONFIGURATION_URL when set.
// With --local (or an empty URL), it only reads ~/.silabs/gavel/ai-configuration.json.
// It prints the source that was used.
func loadAiConfiguration() ([]byte, error) {
	remoteURL := resolvedAiConfigurationURL()
	if !preferLocalAiConfiguration && remoteURL != "" {
		body, err := w_go.HttpGetWithTimeout(remoteURL, aiConfigurationTimeout)
		if err == nil && len(body) > 0 {
			fmt.Printf("Using AI configuration from %s\n", remoteURL)
			return body, nil
		}
	}

	path, err := localAiConfigurationPath()
	if err != nil {
		return nil, err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		if preferLocalAiConfiguration || remoteURL == "" {
			return nil, fmt.Errorf("ai-configuration unavailable from local file %s: %w", path, err)
		}
		return nil, fmt.Errorf("ai-configuration unavailable from remote URL and local backup %s: %w", path, err)
	}
	if len(body) == 0 {
		if preferLocalAiConfiguration || remoteURL == "" {
			return nil, fmt.Errorf("ai-configuration unavailable: local file %s is empty", path)
		}
		return nil, fmt.Errorf("ai-configuration unavailable from remote URL and local backup %s is empty", path)
	}
	fmt.Printf("Using AI configuration from %s\n", path)
	return body, nil
}
