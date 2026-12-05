package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResourcePackManagement(t *testing.T) {
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "modded")
	packDir := filepath.Join(game, "resourcepacks")
	if err := os.MkdirAll(filepath.Join(packDir, "Local Pack"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(game, "modded.json"), `{"id":"modded","mainClass":"fixture.Main"}`)
	writeListingArchive(t, filepath.Join(game, "modded.jar"), "version.json", `{"pack_version":{"resource":34}}`)
	writeListingArchive(t, filepath.Join(packDir, "Base.zip"), "pack.mcmeta", `{"pack":{"pack_format":34}}`)
	writeListingArchive(t, filepath.Join(packDir, "Old.zip"), "pack.mcmeta", `{"pack":{"pack_format":33}}`)
	writeFixture(t, filepath.Join(packDir, "Local Pack", "pack.mcmeta"), `{"pack":{"pack_format":34}}`)
	options := filepath.Join(game, "options.txt")
	writeFixture(t, options, "version:3955\r\nresourcePacks:[\"vanilla\",\"file/Base.zip\",\"fabric\"]\r\nincompatibleResourcePacks:[\"file/previous.zip\"]\r\nlang:en_us\r\n")

	runLauncher(t, "game", "resourcepacks", "enable", "Old.zip", "--game", "modded")
	runLauncher(t, "game", "resourcepacks", "enable", "Local Pack/", "--game", "modded")
	assertContentRows(t, runLauncher(t, "game", "resourcepacks", "list", "--game", "modded"), []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION", "Local Pack/ Yes 1 Compatible", "Old.zip Yes 2 Too old", "Base.zip Yes 3 Compatible",
	})
	if out := readPackTestFile(t, options); !strings.Contains(out, `incompatibleResourcePacks:["file/previous.zip","file/Old.zip"]`) {
		t.Fatalf("incompatible selection was not saved: %q", out)
	}
	runLauncher(t, "game", "resourcepacks", "move", "Local Pack", "--after", "Base.zip", "--game", "modded")
	assertContentRows(t, runLauncher(t, "game", "resourcepacks", "list", "--game", "modded"), []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION", "Old.zip Yes 1 Too old", "Base.zip Yes 2 Compatible", "Local Pack/ Yes 3 Compatible",
	})
	runLauncher(t, "game", "resourcepacks", "move", "Local Pack", "--before", "Base.zip", "--game", "modded")
	runLauncher(t, "game", "resourcepacks", "move", "Old.zip", "--bottom", "--game", "modded")
	runLauncher(t, "game", "resourcepacks", "move", "Base.zip", "--top", "--game", "modded")
	assertContentRows(t, runLauncher(t, "game", "resourcepacks", "list", "--game", "modded"), []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION", "Base.zip Yes 1 Compatible", "Local Pack/ Yes 2 Compatible", "Old.zip Yes 3 Too old",
	})
	runLauncher(t, "game", "resourcepacks", "disable", "Old.zip", "--game", "modded")
	recorded := readPackTestFile(t, options)
	for _, expected := range []string{"version:3955\r\n", "lang:en_us\r\n", "incompatibleResourcePacks:[\"file/previous.zip\"]\r\n", `"vanilla"`, `"fabric"`} {
		if !strings.Contains(recorded, expected) {
			t.Fatalf("options lost %q: %q", expected, recorded)
		}
	}
	if strings.Contains(recorded, "file/Old.zip") {
		t.Fatalf("disabled resource pack remains selected: %q", recorded)
	}
	if _, err := executeDoctorTest(t, "game", "resourcepacks", "move", "Old.zip", "--top", "--game", "modded"); err == nil {
		t.Fatal("moving a disabled resource pack should fail")
	}
	if _, err := executeDoctorTest(t, "game", "resourcepacks", "move", "Base.zip", "--top", "--bottom", "--game", "modded"); err == nil {
		t.Fatal("conflicting position flags should fail")
	}
	if current := readPackTestFile(t, options); current != recorded {
		t.Fatalf("a failed move changed options: %q", current)
	}
	const damaged = "resourcePacks:[bad JSON]\r\nlang:en_us\r\n"
	writeFixture(t, options, damaged)
	if _, err := executeDoctorTest(t, "game", "resourcepacks", "enable", "Old.zip", "--game", "modded"); err == nil {
		t.Fatal("corrupt options should fail")
	}
	if got := readPackTestFile(t, options); got != damaged {
		t.Fatalf("corrupt options were overwritten: %q", got)
	}
}

func TestResourcePackManagementPreservesLegacyIDs(t *testing.T) {
	t.Chdir(t.TempDir())
	packDir := filepath.Join(".minecraft", "resourcepacks")
	if err := os.MkdirAll(packDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeListingArchive(t, filepath.Join(packDir, "Legacy.zip"), "pack.mcmeta", `{"pack":{"pack_format":3}}`)
	options := filepath.Join(".minecraft", "options.txt")
	writeFixture(t, options, "version:1343\nresourcePacks:[]\n")
	if out := runLauncher(t, "game", "resourcepacks", "enable", "Legacy.zip"); !strings.Contains(out, "shared directory") {
		t.Fatalf("missing shared scope: %q", out)
	}
	if got := readPackTestFile(t, options); got != "version:1343\nresourcePacks:[\"Legacy.zip\"]\n" {
		t.Fatalf("legacy ID changed format: %q", got)
	}
}

func TestIrisShaderManagement(t *testing.T) {
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "modded")
	for _, directory := range []string{"config", "shaderpacks"} {
		if err := os.MkdirAll(filepath.Join(game, directory), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(game, "modded.json"), `{"id":"modded","mainClass":"fixture.Main"}`)
	const pack = "云🌤=Local.zip"
	writeListingArchive(t, filepath.Join(game, "shaderpacks", pack), "shaders/composite.fsh", "")
	writeListingArchive(t, filepath.Join(game, "shaderpacks", "Second.zip"), "shaders/composite.fsh", "")
	config := filepath.Join(game, "config", "iris.properties")
	const unrelated = "# Keep this comment\r\nmaxShadowRenderDistance=\r\n  32\r\n"
	writeFixture(t, config, unrelated+"enableShaders=false\r\nshaderPack=\r\n")
	if out := runLauncher(t, "game", "shaderpacks", "select", pack, "--game", "modded"); !strings.Contains(out, "Shaders: Off\nSelected: "+pack) {
		t.Fatalf("select changed the switch or lost the pack name: %q", out)
	}
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list", "--game", "modded"), []string{
		"Shaders: Off", "", "NAME SELECTED", "Second.zip No", pack + " Yes",
	})
	runLauncher(t, "game", "shaderpacks", "on", "--game", "modded")
	if out := runLauncher(t, "game", "shaderpacks", "select", "Second.zip", "--game", "modded"); !strings.Contains(out, "Shaders: On\nSelected: Second.zip") {
		t.Fatalf("select changed the switch or lost the pack name: %q", out)
	}
	runLauncher(t, "game", "shaderpacks", "off", "--game", "modded")
	if got := readPackTestFile(t, config); !strings.Contains(got, unrelated) || !strings.Contains(got, "shaderPack=Second.zip\r\n") || !strings.Contains(got, "enableShaders=false\r\n") {
		t.Fatalf("Iris config or its unrelated contents were lost: %q", got)
	}
}

func TestOptiFineShaderManagement(t *testing.T) {
	t.Chdir(t.TempDir())
	root := ".minecraft"
	packDir := filepath.Join(root, "shaderpacks")
	if err := os.MkdirAll(packDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"First.zip", "Second.zip"} {
		writeListingArchive(t, filepath.Join(packDir, name), "shaders/composite.fsh", "")
	}
	config := filepath.Join(root, "optionsshaders.txt")
	writeFixture(t, config, "# comment\nshaderPack=First.zip\nshadowResMul=0.5\n")
	runLauncher(t, "game", "shaderpacks", "off")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: Off", "", "NAME SELECTED", "First.zip Yes", "Second.zip No",
	})
	runLauncher(t, "game", "shaderpacks", "select", "Second.zip")
	if got := readPackTestFile(t, config); got != "# comment\nshadowResMul=0.5\nshaderPack=OFF\n" {
		t.Fatalf("selecting while off modified the OptiFine switch: %q", got)
	}
	runLauncher(t, "game", "shaderpacks", "on")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: On", "", "NAME SELECTED", "First.zip No", "Second.zip Yes",
	})
	if got := readPackTestFile(t, config); got != "# comment\nshadowResMul=0.5\nshaderPack=Second.zip\n" {
		t.Fatalf("OptiFine options or saved selection changed unexpectedly: %q", got)
	}
	if err := os.Mkdir(filepath.Join(root, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(root, "config", "iris.properties"), "enableShaders=true\n")
	if _, err := executeDoctorTest(t, "game", "shaderpacks", "off"); err == nil || !strings.Contains(err.Error(), "multiple shader renderers") {
		t.Fatalf("expected ambiguous renderer error: %v", err)
	}
	runLauncher(t, "game", "shaderpacks", "off", "--renderer", "iris")
	if got := readPackTestFile(t, config); !strings.Contains(got, "shaderPack=Second.zip") {
		t.Fatalf("acting on Iris changed the OptiFine configuration: %q", got)
	}
}

func TestShaderManagementCreatesSettingsForInstalledOculus(t *testing.T) {
	t.Chdir(t.TempDir())
	root := ".minecraft"
	for _, directory := range []string{"mods", "shaderpacks"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeListingArchive(t, filepath.Join(root, "mods", "oculus.jar"), "META-INF/mods.toml", "[[mods]]\nmodId=\"oculus\"\nversion=\"1.0\"\n")
	writeListingArchive(t, filepath.Join(root, "shaderpacks", "First.zip"), "shaders/composite.fsh", "")
	if _, err := executeDoctorTest(t, "game", "shaderpacks", "on"); err == nil || !strings.Contains(err.Error(), "select a shader pack") {
		t.Fatalf("turning on an unselected renderer should fail: %v", err)
	}
	runLauncher(t, "game", "shaderpacks", "select", "First.zip")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: Off", "", "NAME SELECTED", "First.zip Yes",
	})
	runLauncher(t, "game", "shaderpacks", "on")
	if out := readPackTestFile(t, filepath.Join(root, "config", "oculus.properties")); !strings.Contains(out, "enableShaders=true") {
		t.Fatalf("Oculus switch not saved: %q", out)
	}
}

func readPackTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- Path belongs to a test fixture.
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
