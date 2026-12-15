// SPDX-License-Identifier: Zlib
//
// Copyright (c) 2026 Silicon Labs

package main

import (
	"regexp"
	"testing"

	"github.com/SiliconLabsSoftware/ai-go/ai_llm"
	"github.com/SiliconLabsSoftware/util-go/w_pkg"
)

var gavelVersionForm = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func TestGavelVersion(t *testing.T) {
	v := GavelVersion()
	if v == "" {
		t.Error("GavelVersion() is empty")
	}
	if !gavelVersionForm.MatchString(v) {
		t.Errorf("GavelVersion() = %q, want x.y.z (three dot-separated non-negative integers)", v)
	}
}

func TestInitInternalRegistries(t *testing.T) {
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
