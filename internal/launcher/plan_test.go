package launcher

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/gofrs/flock"
	"github.com/zeithrold/block/internal/javaruntime"
)

func TestResolveAndPlanInheritedVersion(t *testing.T) {
	w := NewWorkspace(t.TempDir())
	file(t, w.Root, "versions/parent/parent.json", `{
		"id":"parent","type":"release","mainClass":"vanilla.Main","assetIndex":{"id":"game"},
		"javaVersion":{"majorVersion":21},"downloads":{"client":{}},
		"arguments":{"jvm":["-cp","${classpath}"],"game":["--username","${auth_player_name}","--gameDir","${game_directory}"]},
		"libraries":[{"name":"test:lib:1"},{"name":"test:platform:1","rules":[{"action":"allow","os":{"name":"elsewhere"}}]}]
	}`)
	file(t, w.Root, "versions/child/child.json", `{
		"id":"child","inheritsFrom":"parent","mainClass":"loader.Main",
		"arguments":{"game":[{"rules":[{"action":"allow","features":{"has_custom_resolution":true}}],"value":["--width","123"]},"--loader"]},
		"libraries":[{"name":"test:lib:2"}]
	}`)
	file(t, w.Root, "versions/parent/parent.jar", "")
	file(t, w.Root, "libraries/test/lib/2/lib-2.jar", "")
	hash := strings.Repeat("a", 40)
	file(t, w.Root, "assets/indexes/game.json", `{"objects":{"asset":{"hash":"`+hash+`"}}}`)
	file(t, w.Root, "versions/broken/broken.json", "{")
	found, err := w.Discover()
	if err != nil || len(found) != 3 || found[0].ID != "broken" || found[0].Problem == nil {
		t.Fatalf("discovery: %v, %v", found, err)
	}
	v, err := w.Resolve("child")
	if err != nil || v.JavaMajor() != 21 {
		t.Fatalf("resolve: %+v, %v", v, err)
	}
	settings, err := w.Settings()
	if err != nil {
		t.Fatal(err)
	}
	settings.Launch.DataMode = "isolated"
	p, err := w.Plan(v, settings, javaruntime.Runtime{Arch: runtime.GOARCH})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), hash) || len(p.Missing) != 1 {
		t.Fatalf("missing asset check: %v", err)
	}
	args, err := p.args(Session{Player: "Steve"}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	expected := strings.Join([]string{
		"-cp",
		filepath.Join(w.Root, "libraries", "test", "lib", "2", "lib-2.jar") +
			string(os.PathListSeparator) + filepath.Join(w.Root, "versions", "parent", "parent.jar"),
		"loader.Main", "--username", "Steve", "--gameDir", filepath.Join(w.Root, "versions", "child"), "--loader",
	}, "\n")
	if got := strings.Join(args, "\n"); got != expected {
		t.Fatalf("arguments:\n%s\nwant:\n%s", got, expected)
	}
}

func TestResolveBrokenInheritance(t *testing.T) {
	w := NewWorkspace(t.TempDir())
	file(t, w.Root, "versions/child/child.json", `{"id":"child","inheritsFrom":"parent"}`)
	if _, err := w.Resolve("child"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing parent: %v", err)
	}
	file(t, w.Root, "versions/parent/parent.json", `{"id":"parent","inheritsFrom":"child"}`)
	if _, err := w.Resolve("child"); err == nil || !strings.Contains(err.Error(), "circular") {
		t.Fatalf("circular inheritance: %v", err)
	}
}

func TestLockCoversGameDirectory(t *testing.T) {
	gameDir := t.TempDir()
	lock := flock.New(filepath.Join(gameDir, ".block-launch.lock"))
	if err := lock.Lock(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Close() })
	p := Plan{GameDir: gameDir}
	err := p.Run(t.Context(), false, func(context.Context) (Session, error) {
		t.Error("credentials were requested for a locked directory")
		return Session{}, nil
	}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "another Minecraft launch") {
		t.Fatalf("expected lock conflict, got %v", err)
	}
}

func TestNativeExtractionAndLegacyAssets(t *testing.T) {
	w := NewWorkspace(t.TempDir())
	file(t, w.Root, "assets/objects/sample", "asset")
	natives := t.TempDir()
	for _, name := range []string{"META-INF/maven/file", "library.bin", "../outside.bin"} {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, "native"); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		file(t, w.Root, "libraries/fixture.jar", buffer.String())
		p := Plan{
			workspace: w, natives: []nativeArchive{{Path: "libraries/fixture.jar"}},
			assets: []assetCopy{{Name: "textures/test.png", Source: "assets/objects/sample", Dest: filepath.Join(w.Root, "resources")}},
		}
		err = p.prepareFiles(t.Context(), natives)
		if name == "../outside.bin" {
			if err == nil {
				t.Fatal("archive path traversal was accepted")
			}
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(filepath.Join(natives, "library.bin")); err != nil || string(data) != "native" { // #nosec G304 -- Path is inside the test fixture directory.
		t.Fatalf("native extraction: %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(natives, "META-INF")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("metadata should be skipped, stat error: %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(w.Root, "resources", "textures", "test.png")); err != nil || string(data) != "asset" {
		t.Fatalf("legacy asset copy: %q, %v", data, err)
	}
}

func TestRedactsTokenAcrossWrites(t *testing.T) {
	var output bytes.Buffer
	writer := &redactingWriter{lock: &sync.Mutex{}, out: &output, token: []byte("secret-token")}
	for _, chunk := range []string{"normal ", "secret", "-to", "ken secret-token ; sec", "ond ", "se"} {
		if _, err := io.WriteString(writer, chunk); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.flush(); err != nil {
		t.Fatal(err)
	}
	if output.String() != "normal [redacted] [redacted] ; second se" {
		t.Fatalf("unexpected redaction: %q", &output)
	}
}

func file(t *testing.T, root, name, contents string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}
