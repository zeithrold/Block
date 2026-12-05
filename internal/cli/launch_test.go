package cli

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/zeithrold/block/internal/engine"
)

func TestMain(m *testing.M) {
	if os.Getenv("BLOCK_TEST_JAVA") == "1" && len(os.Args) > 1 {
		switch {
		case os.Args[1] == "-XshowSettings:properties":
			fmt.Fprintf(os.Stderr, "java.specification.version = 21\njava.version = 21.0.1\nos.arch = %s\nos.version = 1.0\n", runtime.GOARCH)
			os.Exit(0)
		case slices.Contains(os.Args, "fixture.Main"):
			cwd, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			gameIndex := slices.Index(os.Args, "--gameDir") + 1
			if gameIndex == 0 || gameIndex >= len(os.Args) || !sameDirectory(cwd, os.Args[gameIndex]) {
				fmt.Fprintln(os.Stderr, "game dir does not match process cwd")
				os.Exit(3)
			}
			flags := strings.Join(os.Args[1:], "\n")
			if err := os.MkdirAll("saves", 0o700); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(4)
			}
			if err := os.WriteFile(filepath.Join("saves", "fixture.txt"), []byte(flags), 0o600); err != nil { // #nosec G703 -- The test subprocess writes a fixed file in its temporary cwd.
				fmt.Fprintln(os.Stderr, err)
				os.Exit(4)
			}
			if os.Getenv("BLOCK_TEST_JAVA_FAIL") == "1" {
				if _, err := fmt.Fprintln(os.Stdout, "fixture game stdout"); err != nil {
					os.Exit(5)
				}
				if _, err := fmt.Fprintln(os.Stderr, "fixture game stderr"); err != nil {
					os.Exit(5)
				}
				os.Exit(17)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}

func sameDirectory(first, second string) bool {
	firstInfo, firstErr := os.Stat(first)
	secondInfo, secondErr := os.Stat(second) // #nosec G703 -- This compares the launch argument to the fixture directory.
	return firstErr == nil && secondErr == nil && os.SameFile(firstInfo, secondInfo)
}

func TestLauncherCommands(t *testing.T) {
	workspace := filepath.Join(t.TempDir(), "Workspace 空格")
	gameRoot := filepath.Join(workspace, ".minecraft")
	versionDir := filepath.Join(gameRoot, "versions", "vanilla")
	configDir := t.TempDir()
	t.Setenv("AppData", configDir)
	t.Setenv("HOME", configDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Chdir(t.TempDir())
	t.Setenv("BLOCK_TEST_JAVA", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	runLauncher(t, "java", "add", "test-21", executable)
	runLauncher(t, "java", "add", "another-21", executable)
	runLauncher(t, "java", "use", "test-21")
	out := runLauncher(t, "java", "list")
	if !strings.Contains(out, "test-21") || !strings.Contains(out, "21.0.1") {
		t.Fatalf("unexpected registry output: %s", out)
	}
	if err := os.MkdirAll(versionDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(versionDir, "vanilla.json"), `{
		"id":"vanilla","type":"release","mainClass":"fixture.Main","javaVersion":{"majorVersion":21},
		"arguments":{"jvm":["-cp","${classpath}"], "game":["--username","${auth_player_name}","--gameDir","${game_directory}"]}
	}`)
	writeFixture(t, filepath.Join(versionDir, "vanilla.jar"), "")
	t.Chdir(workspace)
	if out := runLauncher(t, "versions", "list"); !strings.Contains(out, "vanilla") {
		t.Fatalf("missing discovered version: %s", out)
	}
	if out := runLauncher(t, "launch", "vanilla", "--dry-run"); !strings.Contains(out, "test-21") ||
		!strings.Contains(out, "shared") {
		t.Fatalf("unexpected shared plan: %s", out)
	}
	runLauncher(t, "auth", "add", "offline", "Alex")
	if out := runLauncher(t, "launch", "vanilla"); !strings.Contains(out, "Launching Minecraft vanilla as Alex.") {
		t.Fatalf("missing launch message %q", out)
	}
	assertLaunchMarker(t, gameRoot)

	writeFixture(t, filepath.Join(gameRoot, "block.toml"), "this file should not be read")
	writeFixture(t, filepath.Join(workspace, "block.toml"), "[launch]\ndata_mode = 'isolated'\n[java]\nruntime = 'another-21'\njvm_args = ['-Dfixture.label=with spaces']\n")
	if out := runLauncher(t, "launch", "vanilla", "--dry-run", "--java", "test-21"); !strings.Contains(out, "test-21") ||
		!strings.Contains(out, "isolated") {
		t.Fatalf("unexpected isolated plan: %s", out)
	}
	runLauncher(t, "launch", "vanilla")
	isolated := assertLaunchMarker(t, versionDir)
	if !strings.Contains(isolated, "-Dfixture.label=with spaces\n") {
		t.Fatalf("JVM argument boundaries were changed: %q", isolated)
	}
	assertLaunchMarker(t, gameRoot)
	runLauncher(t, "java", "remove", "test-21")

	t.Setenv("BLOCK_TEST_JAVA_FAIL", "1")
	out, err = executeDoctorTest(t, "launch", "vanilla")
	var exit engine.GameExit
	if !errors.As(err, &exit) || exit.Code != 17 || !strings.Contains(out, "fixture game stdout") ||
		!strings.Contains(out, "fixture game stderr") {
		t.Fatalf("launch did not pass through process output and exit status %q, %v", out, err)
	}
	if err := os.Remove(filepath.Join(versionDir, "vanilla.jar")); err != nil {
		t.Fatal(err)
	}
	out, err = executeDoctorTest(t, "launch", "vanilla", "--dry-run")
	if err == nil || !strings.Contains(err.Error(), "missing 1 file(s)") || !strings.Contains(out, "Game directory") {
		t.Fatalf("dry-run did not show the plan alongside its validation error %q, %v", out, err)
	}
}

func runLauncher(t *testing.T, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.ExecuteContext(t.Context()); err != nil {
		t.Fatalf("block-cli %q: %v\n%s", args, err, &out)
	}
	return out.String()
}

func assertLaunchMarker(t *testing.T, gameDir string) string {
	t.Helper()
	marker, err := os.ReadFile(filepath.Join(gameDir, "saves", "fixture.txt")) // #nosec G304 -- Path is inside the test fixture directory.
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(marker, []byte("--username\nAlex\n")) ||
		!bytes.Contains(marker, []byte("--gameDir\n")) {
		t.Fatalf("unexpected Java arguments: %s", marker)
	}
	return string(marker)
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
