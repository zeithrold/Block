package cli

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestResourcePacksListDetails(t *testing.T) {
	t.Chdir(t.TempDir())
	versionDir := filepath.Join(".minecraft", "versions", "modded")
	baseDir := filepath.Join(".minecraft", "versions", "base")
	packDir := filepath.Join(versionDir, "resourcepacks")
	for _, path := range []string{baseDir, filepath.Join(packDir, "Old Look"), filepath.Join(packDir, "Upcoming")} {
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, "block.toml", "[launch]\ndata_mode = 'isolated'\n")
	writeFixture(t, filepath.Join(versionDir, "modded.json"), `{"id":"modded","inheritsFrom":"base"}`)
	writeFixture(t, filepath.Join(baseDir, "base.json"), `{"id":"base","mainClass":"fixture.Main"}`)
	writeListingArchive(t, filepath.Join(baseDir, "base.jar"), "version.json", `{"pack_version":{"resource_major":97,"resource_minor":1,"data_major":121}}`)
	writeListingArchive(t, filepath.Join(packDir, "Clear UI.zip"), "pack.mcmeta", `{"pack":{"min_format":[97,1],"max_format":97,"description":{"text":"§aCleaner menus","extra":[{"text":" and icons"}]}}}`)
	writeFixture(t, filepath.Join(packDir, "Old Look", "pack.mcmeta"), `{"pack":{"pack_format":34,"supported_formats":[33,34],"description":"Classic look"}}`)
	writeFixture(t, filepath.Join(packDir, "Upcoming", "pack.mcmeta"), `{"pack":{"min_format":[97,2],"max_format":[98],"description":["New ",{"text":"textures"}]}}`)
	writeFixture(t, filepath.Join(packDir, "Damaged.zip"), "not a zip")
	writeFixture(t, filepath.Join(versionDir, "options.txt"), "version:5023\r\nresourcePacks:[\"vanilla\",\"file/Clear UI.zip\",\"file/Damaged.zip\"]\r\n")
	out := runLauncher(t, "game", "resourcepacks", "list", "--game", "modded")
	assertContentRows(t, out, []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION",
		"Damaged.zip Yes 1 Unknown",
		"Clear UI.zip Yes 2 Compatible Cleaner menus and icons",
		"Old Look/ No — Too old Classic look",
		"Upcoming/ No — Too new New textures",
	})
}

func TestSharedResourcePacksListWithoutTarget(t *testing.T) {
	t.Chdir(t.TempDir())
	packDir := filepath.Join(".minecraft", "resourcepacks")
	if err := os.MkdirAll(packDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeListingArchive(t, filepath.Join(packDir, "Local.zip"), "pack.mcmeta", `{"pack":{"pack_format":34,"description":"Local pack"}}`)
	out := runLauncher(t, "game", "resourcepacks", "list")
	assertContentRows(t, out, []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION",
		"Local.zip Unknown — Unknown Local pack",
	})
	writeFixture(t, filepath.Join(".minecraft", "options.txt"), `resourcePacks:["file/Local.zip"]`)
	out = runLauncher(t, "game", "resourcepacks", "list")
	assertContentRows(t, out, []string{
		"NAME SELECTED PRIORITY COMPATIBILITY DESCRIPTION",
		"Local.zip Yes 1 Unknown Local pack",
	})
}

func writeListingArchive(t *testing.T, path, entry, content string) {
	t.Helper()
	writeListingArchiveEntries(t, path, map[string]string{entry: content})
}

func writeListingArchiveEntries(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	writeFixture(t, path, listingArchive(t, entries))
}

func listingArchive(t *testing.T, entries map[string]string) string {
	t.Helper()
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	for entry, content := range entries {
		file, err := archive.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return data.String()
}

func assertContentRows(t *testing.T, output string, want []string) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for i := range lines {
		lines[i] = strings.Join(strings.Fields(lines[i]), " ")
	}
	if !slices.Equal(lines, want) {
		t.Fatalf("unexpected content list:\n%s\nexpected rows:\n%s", output, strings.Join(want, "\n"))
	}
}
