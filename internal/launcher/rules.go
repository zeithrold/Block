package launcher

import (
	"fmt"
	"regexp"
	"runtime"

	"github.com/zeithrold/block/internal/javaruntime"
)

type rule struct {
	Action string `json:"action"`
	OS     struct {
		Name    string `json:"name,omitempty"`
		Arch    string `json:"arch,omitempty"`
		Version string `json:"version,omitempty"`
	} `json:"os,omitzero"`
	Features map[string]bool `json:"features,omitempty"`
}

type platform struct {
	name, arch, version string
	bits                string
}

func host(java javaruntime.Runtime) platform {
	name := runtime.GOOS
	if name == "darwin" {
		name = "osx"
	}
	bits := "64"
	if java.Arch == "386" || java.Arch == "arm" {
		bits = "32"
	}
	return platform{name: name, arch: java.JavaArch, version: java.OSVersion, bits: bits}
}

func allowed(rules []rule, host platform) (bool, error) {
	allow := len(rules) == 0
	for _, rule := range rules {
		if rule.Action != "allow" && rule.Action != "disallow" {
			return false, fmt.Errorf("unknown rule action %q", rule.Action)
		}
		arch, err := matches(rule.OS.Arch, host.arch)
		if err != nil {
			return false, err
		}
		version, err := matches(rule.OS.Version, host.version)
		if err != nil {
			return false, err
		}
		if (rule.OS.Name == "" || rule.OS.Name == host.name) && arch && version && featuresMatch(rule.Features) {
			allow = rule.Action == "allow"
		}
	}
	return allow, nil
}

func matches(pattern, value string) (bool, error) {
	if pattern == "" {
		return true, nil
	}
	return regexp.MatchString(pattern, value)
}

func featuresMatch(features map[string]bool) bool {
	for _, enabled := range features {
		// Block currently starts a standard full game without optional launcher features.
		if enabled {
			return false
		}
	}
	return true
}
