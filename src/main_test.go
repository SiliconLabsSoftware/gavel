package main

import "testing"

func TestGavelVersion(t *testing.T) {
	v := GavelVersion()
	if v == "" {
		t.Error("GavelVersion() is empty")
	}
	if v != "0.0.1" {
		t.Errorf("GavelVersion() = %q, want %q", v, "0.0.1")
	}
}
