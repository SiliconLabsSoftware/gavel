package main

import (
	"regexp"
	"testing"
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
