// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"
)

var gavelVersionForm = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

const testAiConfigurationJSON = `{
  "paths": {
    "wingDistroUrl": "https://artifactory.silabs.net/artifactory/twireless-generic-frontend-artifacts/winst/main/latest/distro.json"
  },
  "llm_hosts": [
    {
      "name": "litellm",
      "alias": ["l"],
      "server_url": "https://litellm.silabs.net",
      "server_type": "vllm",
      "default_language_model": "local-default",
      "default_embedding_model": "databricks-gte-large-en",
      "api_key_variable": "LITELLM_SILABS_NET"
    }
  ]
}
`

func TestGavelVersion(t *testing.T) {
	v := GavelVersion()
	if v == "" {
		t.Error("GavelVersion() is empty")
	}
	if !gavelVersionForm.MatchString(v) {
		t.Errorf("GavelVersion() = %q, want x.y.z (three dot-separated non-negative integers)", v)
	}
}

func writeLocalAiConfiguration(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "ai-configuration.json")
	if err := os.WriteFile(path, []byte(testAiConfigurationJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestInitInternalRegistriesUsesLocalBackup(t *testing.T) {
	prevURL := aiConfigurationURL
	prevPath := aiConfigurationPathOverride
	aiConfigurationURL = ""
	aiConfigurationPathOverride = writeLocalAiConfiguration(t)
	t.Cleanup(func() {
		aiConfigurationURL = prevURL
		aiConfigurationPathOverride = prevPath
	})

	if err := initInternalRegistries(); err != nil {
		t.Fatal(err)
	}
	server := ai_llm.DefaultServer()
	if server == nil || server.Name != "litellm" {
		t.Fatalf("DefaultServer() = %+v", server)
	}
	const wingDistro = "https://artifactory.silabs.net/artifactory/twireless-generic-frontend-artifacts/winst/main/latest/distro.json"
	if got := w_pkg.GetRootDistroUrl(); got != wingDistro {
		t.Fatalf("GetRootDistroUrl() = %q", got)
	}
}

func TestLoadAiConfigurationFallsBackToLocalFile(t *testing.T) {
	prevURL := aiConfigurationURL
	prevPath := aiConfigurationPathOverride
	aiConfigurationURL = ""
	aiConfigurationPathOverride = writeLocalAiConfiguration(t)
	t.Cleanup(func() {
		aiConfigurationURL = prevURL
		aiConfigurationPathOverride = prevPath
	})

	got, err := loadAiConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != testAiConfigurationJSON {
		t.Fatalf("unexpected local backup contents")
	}
}

func TestLoadAiConfigurationErrorsWhenBothMissing(t *testing.T) {
	prevURL := aiConfigurationURL
	prevPath := aiConfigurationPathOverride
	aiConfigurationURL = ""
	aiConfigurationPathOverride = filepath.Join(t.TempDir(), "missing.json")
	t.Cleanup(func() {
		aiConfigurationURL = prevURL
		aiConfigurationPathOverride = prevPath
	})

	_, err := loadAiConfiguration()
	if err == nil {
		t.Fatal("expected error when Artifactory and local backup are unavailable")
	}
}

func TestPreferLocalAiConfigurationFromArgs(t *testing.T) {
	cases := []struct {
		args []string
		want bool
	}{
		{nil, false},
		{[]string{"version"}, false},
		{[]string{"--local"}, true},
		{[]string{"--local=true"}, true},
		{[]string{"--local=false"}, false},
		{[]string{"slt", "site", "--local"}, true},
		{[]string{"--", "--local"}, false},
	}
	for _, tc := range cases {
		if got := preferLocalAiConfigurationFromArgs(tc.args); got != tc.want {
			t.Fatalf("preferLocalAiConfigurationFromArgs(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestLoadAiConfigurationSkipsRemoteWhenLocalFlagSet(t *testing.T) {
	prevURL := aiConfigurationURL
	prevPath := aiConfigurationPathOverride
	prevLocal := preferLocalAiConfiguration
	// Point remote at something that would hang/fail if contacted; --local must not try it.
	aiConfigurationURL = "http://127.0.0.1:1/should-not-be-fetched"
	aiConfigurationPathOverride = writeLocalAiConfiguration(t)
	preferLocalAiConfiguration = true
	t.Cleanup(func() {
		aiConfigurationURL = prevURL
		aiConfigurationPathOverride = prevPath
		preferLocalAiConfiguration = prevLocal
	})

	got, err := loadAiConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != testAiConfigurationJSON {
		t.Fatalf("expected local backup contents with --local")
	}
}
