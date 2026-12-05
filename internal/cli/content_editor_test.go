package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/zeithrold/block/internal/launcher"
)

func TestResourceEditorChangesOrderOnlyAfterConfirmation(t *testing.T) {
	m := newContentEditor(launcher.ResourcePacks, launcher.ContentList{Entries: []launcher.ContentEntry{
		{Name: "Top.zip", ResourcePack: launcher.ResourcePackDetails{Priority: 1}},
		{Name: "Bottom.zip", ResourcePack: launcher.ResourcePackDetails{Priority: 2}},
		{Name: "Available.zip"},
	}})
	m.editKey("d")
	m.editKey("down")
	m.editKey("space")
	if want := []string{"Available.zip", "Bottom.zip", "Top.zip"}; !slices.Equal(m.resourceOrder(), want) {
		t.Fatalf("draft order %v, want %v", m.resourceOrder(), want)
	}
	if !slices.Equal(m.initialOrder, []string{"Top.zip", "Bottom.zip"}) {
		t.Fatalf("draft mutated the original order: %v", m.initialOrder)
	}
	m.editKey("enter")
	if !m.review || m.saved {
		t.Fatal("opening review should not save")
	}
	m.reviewKey("esc")
	if m.review || m.saved {
		t.Fatal("escaping review should not save")
	}
	m.editKey("enter")
	m.reviewKey("enter")
	if !m.saved {
		t.Fatal("confirming review should save")
	}
}

func TestModEditorFindsBothModsInOneJAR(t *testing.T) {
	m := newContentEditor(launcher.Mods, launcher.ContentList{Entries: []launcher.ContentEntry{
		{Name: "combined.jar", Mod: launcher.ModDetails{ID: "example_one", Name: "Example One", Status: "Present"}},
		{Name: "combined.jar", Mod: launcher.ModDetails{ID: "example_two", Name: "Example Two", Status: "Present"}},
		{Name: "other.jar", Mod: launcher.ModDetails{ID: "other", Name: "Other", Status: "Present"}},
	}})
	m.editKey("/")
	for _, ch := range "example_two" {
		m.Update(tea.KeyPressMsg(tea.Key{Code: ch, Text: string(ch)}))
	}
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if visible := m.visibleItems(); !slices.Equal(visible, []int{0}) {
		t.Fatalf("search did not match the second ID in the same JAR: %v", visible)
	}
	m.editKey("space")
	if edits := m.modEdits(); !slices.Equal(edits, []launcher.ModEdit{{File: "combined.jar", Enabled: false}}) {
		t.Fatalf("expected one JAR edit, got %+v", edits)
	}
	if preview := strings.Join(m.previewLines(), "\n"); !strings.Contains(preview, "Example One (example_one)") || !strings.Contains(preview, "Example Two (example_two)") {
		t.Fatalf("preview should show both affected mods: %q", preview)
	}
}

func TestResourcePackEditorChecksForConcurrentChanges(t *testing.T) {
	root := t.TempDir()
	workspace := launcher.NewWorkspace(root)
	game := workspace.Root()
	packDir := filepath.Join(game, "resourcepacks")
	if err := os.MkdirAll(packDir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"A.zip", "B.zip"} {
		writeListingArchive(t, filepath.Join(packDir, file), "pack.mcmeta", `{"pack":{"pack_format":34}}`)
	}
	options := filepath.Join(game, "options.txt")
	writeFixture(t, options, "lang:fr_fr\nresourcePacks:[\"vanilla\",\"file/A.zip\"]\n")
	if err := workspace.ApplyResourcePackOrder(t.Context(), "", game, []string{"A.zip"}, []string{"B.zip", "A.zip"}); err != nil {
		t.Fatal(err)
	}
	saved := readPackTestFile(t, options)
	if saved != "lang:fr_fr\nresourcePacks:[\"vanilla\",\"file/A.zip\",\"file/B.zip\"]\n" {
		t.Fatalf("resource pack editor damaged unrelated settings or the selected order: %q", saved)
	}
	if err := workspace.ApplyResourcePackOrder(t.Context(), "", game, []string{"A.zip"}, nil); err == nil || !strings.Contains(err.Error(), "changed while editing") {
		t.Fatalf("expected a stale selection error, got %v", err)
	}
	if current := readPackTestFile(t, options); current != saved {
		t.Fatalf("a stale save changed options: %q", current)
	}
}

func TestBatchModEditsPreserveAllFilesOnCollision(t *testing.T) {
	workspace := launcher.NewWorkspace(t.TempDir())
	game := workspace.Root()
	mods := filepath.Join(game, "mods")
	if err := os.MkdirAll(mods, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"A.jar", "B.jar", "B.jar.disabled"} {
		writeFixture(t, filepath.Join(mods, file), file)
	}
	changes := []launcher.ModEdit{{File: "A.jar"}, {File: "B.jar"}}
	if err := workspace.ApplyModEdits(t.Context(), "", game, changes); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("expected no-overwrite protection, got %v", err)
	}
	if data := readPackTestFile(t, filepath.Join(mods, "A.jar")); data != "A.jar" {
		t.Fatalf("a failed batch changed the first JAR: %q", data)
	}
	if err := os.Remove(filepath.Join(mods, "B.jar.disabled")); err != nil {
		t.Fatal(err)
	}
	if err := workspace.ApplyModEdits(t.Context(), "", game, changes); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"A.jar", "B.jar"} {
		if data := readPackTestFile(t, filepath.Join(mods, file+".disabled")); data != file {
			t.Fatalf("mod edit lost %s data: %q", file, data)
		}
	}
}
