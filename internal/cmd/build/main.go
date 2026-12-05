// Command build compiles Block using environment variables or the local .env file.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/zeithrold/block/internal/buildconfig"
)

const linkPackage = "github.com/zeithrold/block/internal/buildconfig."

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	values, err := dotenv(".env")
	if err != nil {
		return err
	}
	clientID := input(values, "MICROSOFT_CLIENT_ID")
	apiKey := input(values, "CURSEFORGE_API_KEY")
	if err := buildconfig.ValidateInputs(clientID, apiKey); err != nil {
		return err
	}
	if len(os.Args) == 2 && os.Args[1] == "--check-release-env" {
		if clientID == "" || apiKey == "" {
			return errors.New("release builds require MICROSOFT_CLIENT_ID and CURSEFORGE_API_KEY")
		}
		return nil
	}
	binary := "block"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	flags := "-X " + linkPackage + "MicrosoftClientID=" + clientID + " -X " + linkPackage + "CurseForgeAPIKey=" + apiKey
	build := exec.Command("go", "build", "-trimpath", "-ldflags", flags, "-o", binary, ".")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	return build.Run()
}

func input(dotenv map[string]string, name string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}
	return dotenv[name]
}

func dotenv(path string) (map[string]string, error) {
	values := map[string]string{}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return values, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open local build environment: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimPrefix(strings.TrimSpace(scanner.Text()), "export ")
		name, value, ok := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !ok || (name != "MICROSOFT_CLIENT_ID" && name != "CURSEFORGE_API_KEY") {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[0] == value[len(value)-1] {
			value = value[1 : len(value)-1]
		}
		values[name] = value
	}
	return values, scanner.Err()
}
