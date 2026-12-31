package util

import (
	"runtime/debug"
	"strings"
)

// GetSupportedKubernetesVersion returns the Kubernetes version that this binary is built against in form of "1.xx.yy".
func GetSupportedKubernetesVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		panic("build info not found")
	}
	for _, m := range info.Deps {
		if m.Path != "k8s.io/api" {
			continue
		}
		if m.Replace != nil {
			m = m.Replace
		}
		// convert v0.xx.yy to 1.xx.yy .
		return strings.Replace(m.Version, "v0", "1", 1)
	}
	panic("k8s.io/api not found")
}

// GetSupportedKubernetesMinorVersion returns the same version in form of "1.xx" .
func GetSupportedKubernetesMinorVersion() string {
	v := GetSupportedKubernetesVersion()
	return v[:strings.LastIndex(v, ".")]
}
