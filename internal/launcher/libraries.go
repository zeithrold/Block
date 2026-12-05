package launcher

import (
	"fmt"
	"path"
	"regexp"
	"runtime"
	"strings"

	"github.com/zeithrold/block/internal/javaruntime"
)

type library struct {
	Name      string
	Rules     []rule
	Downloads struct {
		Artifact    *download
		Classifiers map[string]download
	}
	Natives map[string]string
	Extract struct {
		Exclude []string
	}
}

type rule struct {
	Action string
	OS     struct {
		Name    string
		Arch    string
		Version string
	}
	Features map[string]bool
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

func libraryKey(name string) string {
	coordinates, extension, _ := strings.Cut(name, "@")
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 {
		return name
	}
	if extension == "" {
		extension = "jar"
	}
	return strings.Join(append(parts[:2:2], parts[3:]...), ":") + "@" + extension
}

func mavenPath(name, classifier string) (string, error) {
	coordinates, extension, _ := strings.Cut(name, "@")
	if extension == "" {
		extension = "jar"
	}
	parts := strings.Split(coordinates, ":")
	if len(parts) < 3 || len(parts) > 4 {
		return "", fmt.Errorf("invalid library coordinates %q", name)
	}
	if len(parts) == 4 && classifier == "" {
		classifier = parts[3]
	}
	for _, part := range append(append([]string{}, parts...), extension) {
		if !mavenPart.MatchString(part) || part == "." || part == ".." {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	group := strings.Split(parts[0], ".")
	for _, part := range group {
		if part == "" {
			return "", fmt.Errorf("invalid library coordinates %q", name)
		}
	}
	filename := parts[1] + "-" + parts[2]
	if classifier != "" {
		if !mavenPart.MatchString(classifier) {
			return "", fmt.Errorf("invalid library classifier %q", classifier)
		}
		filename += "-" + classifier
	}
	return path.Join(strings.Join(group, "/"), parts[1], parts[2], filename+"."+extension), nil
}

var mavenPart = regexp.MustCompile(`^[A-Za-z0-9_.+-]+$`)
