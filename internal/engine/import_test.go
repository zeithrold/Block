package engine

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505 -- Mojang and Modrinth publish SHA-1 checksums.
	"crypto/sha512"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zeithrold/block/internal/launcher"
)

func TestImportWaitsForSupplementAndResumes(t *testing.T) {
	const content = "manually downloaded file"
	e, directory, request := importFixture(t, content)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sub := e.Subscribe()
	defer sub.Close()
	task, err := e.StartImport(ctx, request, true)
	if err != nil {
		t.Fatal(err)
	}
	first := nextImportRequest(t, ctx, task, sub)
	before, ok := task.Supplement(first)
	if !ok || len(before.Missing) != 1 || before.Missing[0].Name != "mods/supplement.jar" {
		t.Fatalf("unexpected supplement request %+v", before)
	}
	before.Missing[0].Name = "changed by subscriber"
	if got, ok := task.Supplement(first); !ok || got.Missing[0].Name != "mods/supplement.jar" {
		t.Fatalf("caller was able to mutate request %+v", got)
	}
	versionPath := filepath.Join(directory, ".minecraft", "versions", "Fixture-Pack")
	assertNotCreated(t, versionPath)
	if err := task.SupplyFiles(first, ""); err != nil {
		t.Fatal(err)
	}
	second := nextImportRequest(t, ctx, task, sub)
	if second == first {
		t.Fatalf("the retry reused request %d", first)
	}
	if err := task.SupplyFiles(first, ""); !errors.Is(err, ErrInputNotPending) {
		t.Fatalf("a response to an old request was accepted %v", err)
	}
	files := t.TempDir()
	if err := os.WriteFile(filepath.Join(files, "renamed.jar"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := task.SupplyFiles(second, files); err != nil {
		t.Fatal(err)
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if result, ok := task.Result(); !ok || result.Name != "Fixture-Pack" || result.Optional != 1 {
		t.Fatalf("unexpected import result %+v", result)
	}
	if snapshot := task.Snapshot(); snapshot.State != TaskSucceeded || snapshot.InputID != 0 || len(snapshot.Dependencies) != 4 {
		t.Fatalf("unexpected final snapshot %+v", snapshot)
	}
	published, err := os.OpenRoot(versionPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = published.Close() }()
	got, err := published.ReadFile(filepath.Join("mods", "supplement.jar"))
	if err != nil || string(got) != content {
		t.Fatalf("the verified file was not published %q %v", got, err)
	}
	data, err := published.ReadFile("Fixture-Pack.json")
	var manifest launcher.Manifest
	if err != nil || json.Unmarshal(data, &manifest) != nil || manifest.Block == nil ||
		manifest.Block.Modpack == nil || manifest.Block.Modpack.Source != "modrinth" {
		t.Fatalf("missing pack provenance in %s, %v", data, err)
	}
}

func TestImportMissingFilesPreviewNoninteractiveAndCancel(t *testing.T) {
	e, directory, request := importFixture(t, "manual file")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var missing *MissingFilesError
	preview, err := e.InspectImport(ctx, request)
	if !errors.As(err, &missing) || preview == nil || preview.ModLoader != "none" || len(missing.Files) != 1 {
		t.Fatalf("unexpected preview %+v, %v", preview, err)
	}
	assertNotCreated(t, filepath.Join(directory, ".minecraft"))
	task, err := e.StartImport(ctx, request, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := task.Wait(ctx); !errors.As(err, &missing) || task.Snapshot().InputID != 0 || task.Snapshot().State != TaskFailed {
		t.Fatalf("noninteractive import did not fail with missing files %v, %+v", err, task.Snapshot())
	}
	sub := e.Subscribe()
	defer sub.Close()
	task, err = e.StartImport(ctx, request, true)
	if err != nil {
		t.Fatal(err)
	}
	id := nextImportRequest(t, ctx, task, sub)
	if !task.Cancel() {
		t.Fatal("a waiting import did not accept cancellation")
	}
	if err := task.Wait(ctx); !errors.Is(err, context.Canceled) || task.Snapshot().State != TaskCancelled {
		t.Fatalf("expected terminal cancellation %v, %+v", err, task.Snapshot())
	}
	if _, available := task.Supplement(id); available {
		t.Fatal("the cancelled request is still visible")
	}
	if err := task.SupplyFiles(id, ""); !errors.Is(err, ErrInputNotPending) {
		t.Fatalf("the cancelled request accepted a response %v", err)
	}
	assertNotCreated(t, preview.GameDirectory)
}

func nextImportRequest(t *testing.T, ctx context.Context, task ImportTask, sub *Subscription) InputRequestID {
	t.Helper()
	for {
		if _, err := sub.Next(ctx); err != nil {
			t.Fatal(err)
		}
		snapshot := task.Snapshot()
		if snapshot.State == TaskWaitingForInput && snapshot.InputID != 0 {
			return snapshot.InputID
		}
		if snapshot.State.Done() {
			t.Fatalf("import finished before requesting files %+v", snapshot)
		}
	}
}

func assertNotCreated(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected path %s %v", path, err)
	}
}

func importFixture(t *testing.T, content string) (*Engine, string, ImportRequest) {
	t.Helper()
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "block.toml"), []byte("[launch]\ndata_mode='isolated'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(directory, "fixture.mrpack")
	index := fmt.Sprintf(`{
		"formatVersion": 1, "game": "minecraft", "name": "Fixture Pack", "versionId": "1",
		"dependencies": {"minecraft": "1.21.1"}, "files": [
			{"path": "mods/supplement.jar", "fileSize": %d, "hashes": {"sha1": %q, "sha512": "%x"}},
			{"path": "mods/optional.jar", "env": {"client": "optional"}}
		]}`, len(content), importSHA1(content), sha512.Sum512([]byte(content)))
	var data bytes.Buffer
	zipWriter := zip.NewWriter(&data)
	entry, err := zipWriter.Create("modrinth.index.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(entry, index); err != nil {
		t.Fatal(err)
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	const client = "Minecraft fixture client"
	manifest := fmt.Sprintf(`{"id":"1.21.1","type":"release","mainClass":"test.Main",
		"downloads":{"client":{"url":"https://example.test/client.jar","sha1":%q,"size":%d}}}`, importSHA1(client), len(client))
	// Both catalog clients use the standard transport. Keep this fixture serial
	// and restore the transport after the engine has joined all its workers.
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = importTransport(func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.String() {
		case "https://api.modrinth.com/v2/version_files":
			body = `{}`
		case "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json":
			body = fmt.Sprintf(`{"versions":[{"id":"1.21.1","url":"https://example.test/version.json","sha1":%q}]}`, importSHA1(manifest))
		case "https://example.test/version.json":
			body = manifest
		case "https://example.test/client.jar":
			body = client
		default:
			return nil, fmt.Errorf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	e := New(directory)
	t.Cleanup(e.Close)
	return e, directory, ImportRequest{Archive: archive}
}

type importTransport func(*http.Request) (*http.Response, error)

func (transport importTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func importSHA1(body string) string {
	return fmt.Sprintf("%x", sha1.Sum([]byte(body))) // #nosec G401 -- Use the checksum expected by upstream metadata in the fixture.
}
