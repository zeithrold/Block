package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGameContentCommandsUseLaunchDataMode(t *testing.T) {
	workspace := t.TempDir()
	t.Chdir(workspace)
	shared := filepath.Join(workspace, ".minecraft")
	isolated := filepath.Join(shared, "versions", "modded")
	for _, path := range []string{
		"mods/shared.jar", "resourcepacks/shared.zip", "shaderpacks/shared.zip",
	} {
		contentFixture(t, shared, path)
	}
	for _, path := range []string{
		"mods/iris.jar.disabled", "mods/notes.txt", "mods/backup.zip", "mods/.hidden.jar",
		"resourcepacks/Faithful.zip", "resourcepacks/Local Pack/pack.mcmeta", "resourcepacks/Unrelated/README.txt",
		"shaderpacks/BSL.ZIP", "shaderpacks/BSL.ZIP.txt", "shaderpacks/Local Shaders/shaders/composite.fsh",
	} {
		contentFixture(t, isolated, path)
	}
	writeListingArchive(t, filepath.Join(isolated, "mods", "sodium.jar"), "fabric.mod.json", `{"id":"sodium","version":"0.5.11"}`)
	for _, group := range []string{"mods", "resourcepacks", "shaderpacks"} {
		out := runLauncher(t, "game", group, "list")
		if !strings.Contains(out, "shared.") || strings.Contains(out, "Local") || strings.Contains(out, "iris") {
			t.Fatalf("unexpected shared %s output: %q", group, out)
		}
	}

	contentFixture(t, isolated, "modded.json")
	if out := runLauncher(t, "game", "mods", "list", "--game", "modded"); !strings.Contains(out, "shared.jar") || strings.Contains(out, "sodium.jar") {
		t.Fatalf("unexpected shared mods output with --game: %q", out)
	}
	writeFixture(t, filepath.Join(workspace, "block.toml"), "[launch]\ndata_mode = 'isolated'\n")
	for _, test := range []struct {
		group         string
		want, exclude []string
	}{
		{"mods", []string{"iris.jar.disabled", "Disabled", "sodium", "Present"}, []string{"notes.txt", "backup.zip", ".hidden.jar"}},
		{"resourcepacks", []string{"Faithful.zip", "Local Pack/"}, []string{"Unrelated"}},
		{"shaderpacks", []string{"BSL.ZIP", "Local Shaders/"}, []string{"BSL.ZIP.txt"}},
	} {
		out := runLauncher(t, "game", test.group, "list", "--game", "modded")
		previous := -1
		for _, want := range test.want {
			index := strings.Index(out, want)
			if index <= previous {
				t.Fatalf("missing or out-of-order %q in %s output: %q", want, test.group, out)
			}
			previous = index
		}
		for _, exclude := range append(test.exclude, "shared.") {
			if strings.Contains(out, exclude) {
				t.Fatalf("unexpected %q in %s output: %q", exclude, test.group, out)
			}
		}
	}
}

func TestGameContentListMissingDirectoryAndVersion(t *testing.T) {
	t.Chdir(t.TempDir())
	if out := runLauncher(t, "game", "shaderpacks", "list"); !strings.Contains(out, "No shader packs found.") {
		t.Fatalf("unexpected empty output: %q", out)
	}
	if _, err := os.Stat(".minecraft"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("list should leave a missing workspace untouched: %v", err)
	}

	contentFixture(t, ".minecraft", "versions/modded/modded.json")
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	if out := runLauncher(t, "game", "shaderpacks", "list", "--game", "modded"); !strings.Contains(out, `No shader packs found for "modded".`) {
		t.Fatalf("unexpected isolated empty output: %q", out)
	}
	for _, group := range []string{"mods", "resourcepacks", "shaderpacks"} {
		cmd := NewRootCommand()
		cmd.SetArgs([]string{"game", group, "list"})
		if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), "specify --game") {
			t.Fatalf("expected a missing --game error for %s, got %v", group, err)
		}
	}

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"game", "mods", "list", "--game", "missing"})
	if err := cmd.ExecuteContext(t.Context()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("expected a missing game error, got %v", err)
	}
}

func contentFixture(t *testing.T, root, relative string) {
	t.Helper()
	path := filepath.Join(root, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	var content string
	if filepath.Base(path) == "modded.json" {
		content = `{"id":"modded","mainClass":"fixture.Main"}`
	}
	writeFixture(t, path, content)
}
