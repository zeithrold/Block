package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModListAndDetails(t *testing.T) {
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "modded")
	mods := filepath.Join(game, "mods")
	if err := os.MkdirAll(mods, 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(game, "modded.json"), `{
		"id":"modded", "mainClass":"fixture.Main", "block":{"minecraft":"1.20.1", "modloader":"fabric-0.16.14"}
	}`)
	writeListingArchive(t, filepath.Join(mods, "map.jar"), "fabric.mod.json", `{
		"id":"map_overlays","name":"Map Overlays","version":"3.1.0","description":"Adds overlays.",
		"depends":{"minecraft":">=1.21","fabricloader":">=0.16.0","example_api":["1.0.0", "2.x"]}
	}`)
	writeListingArchive(t, filepath.Join(mods, "map-old.jar.disabled"), "fabric.mod.json", `{
		"id":"map_overlays","name":"Map Overlays","version":"2.0.0"
	}`)
	writeListingArchiveEntries(t, filepath.Join(mods, "lanterns.jar"), map[string]string{
		"META-INF/neoforge.mods.toml": `
[[mods]]
modId = "better_lanterns"
displayName = "Better Lanterns"
version = "${file.jarVersion}"
[[mods]]
modId = "lantern_api"
displayName = "Lantern API"
version = "2.0"
`,
		"META-INF/MANIFEST.MF": "Manifest-Version: 1.0\r\nImplementation-Version: 2.0.\r\n 0\r\n\r\nName: other\r\nImplementation-Version: wrong\r\n",
	})
	writeListingArchiveEntries(t, filepath.Join(mods, "universal.jar"), map[string]string{
		"fabric.mod.json": `{"id":"universal","name":"Universal","version":"1.2.0","jars":[{"file":"META-INF/jars/nested.jar"}]}`,
		"META-INF/mods.toml": `
[[mods]]
modId = "universal"
displayName = "Other variant"
version = "1.0"
`,
		"META-INF/jars/nested.jar": "nested library bytes",
	})
	writeListingArchive(t, filepath.Join(mods, "unknown.jar"), "data/example.txt", "plain JAR")
	writeFixture(t, filepath.Join(mods, "broken.jar"), "broken ZIP")
	assertContentRows(t, runLauncher(t, "game", "mods", "list", "--game", "modded"), []string{
		"Loader: Fabric 0.16.14", "",
		"MOD VERSION STATUS",
		"Better Lanterns 2.0.0 Incompatible (requires NeoForge)",
		"broken.jar — Unreadable (could not read JAR)",
		"Lantern API 2.0 Incompatible (requires NeoForge)",
		"Map Overlays 2.0.0 Disabled",
		"Map Overlays 3.1.0 Incompatible (requires Minecraft 1.21+)",
		"Universal 1.2.0 Present",
		"unknown.jar — Unrecognized (missing mod metadata)",
	})
	assertContentRows(t, runLauncher(t, "game", "mods", "list", "--game", "modded", "--details"), []string{
		"Loader: Fabric 0.16.14", "",
		"MOD ID VERSION STATUS FILE",
		"Better Lanterns better_lanterns 2.0.0 Incompatible (requires NeoForge) lanterns.jar",
		"broken.jar — — Unreadable (could not read JAR) broken.jar",
		"Lantern API lantern_api 2.0 Incompatible (requires NeoForge) lanterns.jar",
		"Map Overlays map_overlays 2.0.0 Disabled map-old.jar.disabled",
		"Map Overlays map_overlays 3.1.0 Incompatible (requires Minecraft 1.21+) map.jar",
		"Universal universal 1.2.0 Present universal.jar",
		"unknown.jar — — Unrecognized (missing mod metadata) unknown.jar",
	})
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"game", "mods", "show", "map_overlays", "--game", "modded"})
	if err := cmd.ExecuteContext(t.Context()); err == nil || !strings.Contains(err.Error(), `"map-old.jar.disabled", "map.jar"`) {
		t.Fatalf("expected ambiguous ID and filename candidates, got %v", err)
	}
	assertContentRows(t, runLauncher(t, "game", "mods", "show", "map.jar", "--game", "modded"), []string{
		"Map Overlays 3.1.0", "", "FIELD VALUE", "ID map_overlays", "Metadata Fabric",
		"Status Incompatible (requires Minecraft 1.21+)", "File " + filepath.Join("mods", "map.jar"), "", "Description", "Adds overlays.",
		"", "Required dependencies", "ID CONSTRAINT", "example_api 1.0.0 || 2.x", "fabricloader >=0.16.0", "minecraft >=1.21",
	})
	out := runLauncher(t, "game", "mods", "show", "lanterns.jar", "--game", "modded")
	if !strings.Contains(out, "Better Lanterns 2.0.0") || !strings.Contains(out, "Lantern API 2.0") {
		t.Fatalf("expected both mods in a single JAR, got %q", out)
	}
	if err := os.Mkdir(filepath.Join(game, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, filepath.Join(game, "config", "fabric_loader_dependencies.json"), `{"version":1,"overrides":{}}`)
	if out := runLauncher(t, "game", "mods", "show", "map.jar", "--game", "modded"); strings.Contains(out, "Incompatible") {
		t.Fatalf("local Fabric overrides may change declared constraints: %q", out)
	}
}

func TestModListUsesDiscoveredForgeLoader(t *testing.T) {
	t.Chdir(t.TempDir())
	game := filepath.Join(".minecraft", "versions", "forge")
	mods := filepath.Join(".minecraft", "mods")
	for _, dir := range []string{game, mods} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, filepath.Join(game, "forge.json"), `{
		"id":"forge", "mainClass":"fixture.Main", "libraries":[{"name":"net.minecraftforge:forge:1.20.1-47.4.0"}]
	}`)
	writeListingArchive(t, filepath.Join(game, "forge.jar"), "version.json", `{"id":"1.20.1"}`)
	writeListingArchive(t, filepath.Join(mods, "forge-mod.jar"), "META-INF/mods.toml", `
[[mods]]
modId = "forge_mod"
displayName = "Forge Mod"
version = "4.0"
[[dependencies.forge_mod]]
modId = "minecraft"
mandatory = true
versionRange = "[1.21,)"
side = "BOTH"
`)
	writeListingArchive(t, filepath.Join(mods, "old.jar"), "mcmod.info", `{"modList":[{"modid":"legacy","name":"Legacy Mod","version":"1.0"}]}`)
	assertContentRows(t, runLauncher(t, "game", "mods", "list", "--game", "forge"), []string{
		"Loader: Forge 47.4.0", "", "MOD VERSION STATUS", "Forge Mod 4.0 Incompatible (requires Minecraft 1.21+)", "Legacy Mod 1.0 Present",
	})
	assertContentRows(t, runLauncher(t, "game", "mods", "list"), []string{
		"MOD VERSION STATUS", "Forge Mod 4.0 Present", "Legacy Mod 1.0 Present",
	})
}
