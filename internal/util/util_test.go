package util

import (
	"regexp"
	"strings"
	"testing"

	_ "k8s.io/api/core/v1" // Build info only has the modules linked to the binary.
)

func TestGetSupportedKubernetesVersion(t *testing.T) {
	v := GetSupportedKubernetesVersion()
	if !regexp.MustCompile(`^1\.\d+\.\d+$`).MatchString(v) {
		t.Fatalf("unexpected version: %s", v)
	}
	minor := GetSupportedKubernetesMinorVersion()
	if !regexp.MustCompile(`^1\.\d+$`).MatchString(minor) || !strings.HasPrefix(v, minor+".") {
		t.Fatalf("unexpected minor version: %s", minor)
	}
}
