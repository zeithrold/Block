package javaruntime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Runtime struct {
	Name       string
	Executable string
	Major      int
	Version    string
	Arch       string
	OSVersion  string
	JavaArch   string
}

func inspect(ctx context.Context, name, path string) (Runtime, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Runtime{}, fmt.Errorf("check Java %q at %s: %w", name, path, err)
	}
	if !info.Mode().IsRegular() {
		return Runtime{}, fmt.Errorf("runtime %q at %s must be a regular file", name, path)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, path, "-XshowSettings:properties", "-version") // #nosec G204 -- Executable comes from the user-managed Java registry.
	cmd.WaitDelay = time.Second
	for _, value := range os.Environ() {
		key, _, _ := strings.Cut(value, "=")
		switch strings.ToUpper(key) {
		case "JAVA_TOOL_OPTIONS", "JDK_JAVA_OPTIONS", "_JAVA_OPTIONS":
			continue
		}
		cmd.Env = append(cmd.Env, value)
	}
	output, err := cmd.CombinedOutput()
	if probeCtx.Err() != nil {
		return Runtime{}, fmt.Errorf("probe Java %q at %s: %w", name, path, probeCtx.Err())
	}
	if err != nil {
		return Runtime{}, fmt.Errorf("could not run Java %q at %s: %w", name, path, err)
	}
	properties := make(map[string]string)
	for line := range strings.SplitSeq(string(output), "\n") {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), " = "); ok {
			properties[key] = strings.TrimSpace(value)
		}
	}
	major, err := strconv.Atoi(strings.TrimPrefix(properties["java.specification.version"], "1."))
	arch := properties["os.arch"]
	if err != nil || major < 1 || arch == "" || properties["java.version"] == "" {
		return Runtime{}, fmt.Errorf("could not read the version and architecture of Java %q at %s", name, path)
	}
	return Runtime{
		Name: name, Executable: path, Major: major, Version: properties["java.version"],
		Arch: architecture(arch), JavaArch: arch, OSVersion: properties["os.version"],
	}, nil
}

func architecture(arch string) string {
	switch strings.ToLower(arch) {
	case "amd64", "x86_64", "x64":
		return "amd64"
	case "i386", "i486", "i586", "i686", "x86":
		return "386"
	case "aarch64", "arm64":
		return "arm64"
	case "arm", "arm32":
		return "arm"
	default:
		return strings.ToLower(arch)
	}
}

func (r Runtime) compatible(major int) error {
	if major != 0 && r.Major != major {
		return fmt.Errorf("runtime %q is Java %d. This Minecraft version requires Java %d", r.Name, r.Major, major)
	}
	if r.Arch != runtime.GOARCH {
		return fmt.Errorf("runtime %q is %s. This Block build requires %s Java", r.Name, r.Arch, runtime.GOARCH)
	}
	return nil
}

func executablePath(path string) (string, error) {
	if path == "" {
		return "", errors.New("provide the path to the Java executable")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve Java executable: %w", err)
	}
	return path, nil
}
