package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofrs/flock"
)

func TestLocalModInstallAndToggle(t *testing.T) {
	t.Chdir(t.TempDir())
	mods := filepath.Join(".minecraft", "mods")
	writeListingArchive(t, "example.jar", "fabric.mod.json", `{"id":"example","version":"1.0"}`)
	if out := runLauncher(t, "game", "mods", "install", "example.jar"); !strings.Contains(out, "(shared directory)") {
		t.Fatalf("missing shared scope: %q", out)
	}
	if _, err := os.Stat("example.jar"); err != nil {
		t.Fatalf("local source should remain available: %v", err)
	}
	if out := runLauncher(t, "game", "mods", "disable", "example"); !strings.Contains(out, "example.jar.disabled") {
		t.Fatalf("unexpected disable output: %q", out)
	}
	if _, err := os.Stat(filepath.Join(mods, "example.jar")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("active JAR remains after disabling: %v", err)
	}
	if out := runLauncher(t, "game", "mods", "disable", "example"); !strings.Contains(out, "Already disabled") {
		t.Fatalf("toggle is not idempotent: %q", out)
	}
	if _, err := executeDoctorTest(t, "game", "mods", "install", "example.jar"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("install should preserve a disabled copy: %v", err)
	}
	lock := flock.New(filepath.Join(".minecraft", ".block-launch.lock"))
	t.Cleanup(func() { _ = lock.Close() })
	if locked, err := lock.TryLock(); err != nil || !locked {
		t.Fatalf("could not acquire fixture launch lock: %t, %v", locked, err)
	}
	if _, err := executeDoctorTest(t, "game", "mods", "enable", "example"); err == nil || !strings.Contains(err.Error(), "in use") {
		t.Fatalf("expected launch lock to protect the mods directory: %v", err)
	}
	if err := lock.Unlock(); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(mods, "example.jar"), "do not overwrite")
	if _, err := executeDoctorTest(t, "game", "mods", "enable", "example.jar.disabled"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("enable should preserve a destination collision: %v", err)
	}
	if err := os.Remove(filepath.Join(mods, "example.jar")); err != nil {
		t.Fatal(err)
	}
	runLauncher(t, "game", "mods", "enable", "example")
	if out := runLauncher(t, "game", "mods", "list"); !strings.Contains(out, "Present") {
		t.Fatalf("enabled JAR should be visible: %q", out)
	}
	writeFixture(t, "invalid.jar", "not a JAR")
	if _, err := executeDoctorTest(t, "game", "mods", "install", "invalid.jar"); err == nil || !strings.Contains(err.Error(), "invalid mod JAR") {
		t.Fatalf("expected invalid JAR error: %v", err)
	}
}

func TestModCheckAndDoctorReuseLocalDiagnostics(t *testing.T) {
	configDir := t.TempDir()
	t.Setenv("AppData", configDir)
	t.Setenv("HOME", configDir)
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "modded")
	mods := filepath.Join(game, "mods")
	if err := os.MkdirAll(mods, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(game, "modded.json"), `{
		"id":"modded","mainClass":"fixture.Main","javaVersion":{"majorVersion":21},
		"block":{"minecraft":"1.21.1","modloader":"fabric-0.16.14"}
	}`)
	nested := listingArchive(t, map[string]string{
		"fabric.mod.json": `{"id":"module","version":"2.0+build","provides":["module_api"]}`,
	})
	writeListingArchiveEntries(t, filepath.Join(mods, "bundle.jar"), map[string]string{
		"fabric.mod.json":   `{"id":"bundle","version":"1.0","jars":[{"file":"nested/module.jar"}]}`,
		"nested/module.jar": nested,
	})
	writeListingArchive(t, filepath.Join(mods, "caller.jar"), "fabric.mod.json", `{
		"id":"caller","version":"1.0","depends":{"module_api":">=2.0","other_api":"*"},"breaks":{"rival":"*"}
	}`)
	writeListingArchive(t, filepath.Join(mods, "rival.jar"), "fabric.mod.json", `{"id":"rival","version":"1.0"}`)
	writeListingArchive(t, filepath.Join(mods, "rival2.jar"), "fabric.mod.json", `{"id":"rival","version":"2.0"}`)
	writeListingArchive(t, filepath.Join(mods, "disabled.jar.disabled"), "fabric.mod.json", `{"id":"other_api","version":"1.0"}`)
	runLauncher(t, "auth", "add", "offline", "Alex")
	for _, command := range [][]string{{"game", "mods", "check", "--game", "modded"}, {"doctor", "modded"}} {
		out, err := executeDoctorTest(t, command...)
		if !errors.Is(err, ErrCheckFailed) {
			t.Fatalf("expected failed diagnostic status for %v, got %v", command, err)
		}
		for _, want := range []string{"duplicate mod ID in rival.jar, rival2.jar", "missing dependency other_api", "conflicts with rival 1.0"} {
			if !strings.Contains(out, want) {
				t.Fatalf("missing %q in %s", want, out)
			}
		}
		if strings.Contains(out, "module_api") || strings.Contains(out, "Next steps") {
			t.Fatalf("unexpected diagnostic: %q", out)
		}
		if command[0] == "doctor" && (!strings.Contains(out, "Java 21") || !strings.Contains(out, "missing "+filepath.Join("versions", "modded", "modded.jar")) || !strings.Contains(out, "Account")) {
			t.Fatalf("doctor did not report independent checks: %q", out)
		}
	}
}

func executeDoctorTest(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := NewRootCommand()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.ExecuteContext(t.Context())
	return out.String(), err
}
