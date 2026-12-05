package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestShaderPacksListSelectionAndRequirements(t *testing.T) {
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "modded")
	packs := filepath.Join(game, "shaderpacks")
	for _, directory := range []string{"config", "shaderpacks/Local Shaders/shaders"} {
		if err := os.MkdirAll(filepath.Join(game, directory), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(game, "modded.json"), `{"id":"modded","mainClass":"fixture.Main"}`)
	writeFixture(t, filepath.Join(game, "config", "iris.properties"), `shaderPack=\u5149\u5F71\=Local.zip`+"\r\nenableShaders=false\r\n")
	writeListingArchive(t, filepath.Join(packs, "光影=Local.zip"), "wrapped/shaders/shaders.properties", "iris.features.required=CUSTOM_IMAGES \\\n SSBO\niris.features.optional=COMPUTE_SHADERS\n")
	writeFixture(t, filepath.Join(packs, "Local Shaders", "shaders", "shaders.properties"), "version.1.20.1=I6\n")
	writeFixture(t, filepath.Join(packs, "Local Shaders", "pack.mcmeta"), `{"pack":{"description":{"text":"Local lighting"}}}`)
	writeFixture(t, filepath.Join(packs, "光影=Local.zip.txt"), "ignored shader settings sidecar")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list", "--game", "modded"), []string{
		"Shaders: Off", "",
		"NAME SELECTED REQUIRES DESCRIPTION",
		"Local Shaders/ No OptiFine I6+ (Minecraft 1.20.1) Local lighting",
		"光影=Local.zip Yes Iris: CUSTOM_IMAGES, SSBO",
	})
}

func TestShaderPacksListConfigSources(t *testing.T) {
	t.Chdir(t.TempDir())
	root := ".minecraft"
	for _, directory := range []string{"shaderpacks", "config", "versions/optifine"} {
		if err := os.MkdirAll(filepath.Join(root, directory), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Bright.zip", "Soft.zip"} {
		writeListingArchive(t, filepath.Join(root, "shaderpacks", name), "shaders/composite.fsh", "")
	}
	writeFixture(t, filepath.Join(root, "versions", "optifine", "optifine.json"),
		`{"id":"optifine","mainClass":"fixture.Main","libraries":[{"name":"optifine:OptiFine:1.20.1_HD_U_I6"}]}`)
	writeFixture(t, filepath.Join(root, "config", "oculus.properties"), "shaderPack=Bright.zip\nenableShaders=true\n")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: On", "", "NAME SELECTED", "Bright.zip Yes", "Soft.zip No",
	})

	opt := filepath.Join(root, "optionsshaders.txt")
	writeFixture(t, opt, "shaderPack=Soft.zip\n")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: On", "", "NAME SELECTED", "Bright.zip Unknown", "Soft.zip Unknown",
	})
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list", "--game", "optifine"), []string{
		"Shaders: On", "", "NAME SELECTED", "Bright.zip No", "Soft.zip Yes",
	})
	writeFixture(t, opt, "shaderPack=OFF\n")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list", "--game", "optifine"), []string{
		"Shaders: Off", "", "NAME SELECTED", "Bright.zip No", "Soft.zip No",
	})

	writeFixture(t, opt, "shaderPack=Bright.zip\n")
	writeFixture(t, filepath.Join(root, "config", "oculus.properties"), "shaderPack=Bright.zip\nenableShaders=false\n")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: Unknown", "", "NAME SELECTED", "Bright.zip Yes", "Soft.zip No",
	})
}

func TestShaderSwitchWithNoShaderPacks(t *testing.T) {
	t.Chdir(t.TempDir())
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: Unknown", "", "No shader packs found.",
	})
	if err := os.MkdirAll(filepath.Join(".minecraft", "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(".minecraft", "config", "iris.properties"), "enableShaders=false\n")
	assertContentRows(t, runLauncher(t, "game", "shaderpacks", "list"), []string{
		"Shaders: Off", "", "No shader packs found.",
	})
}
