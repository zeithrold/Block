package gameinstall

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505 -- Construct fixtures using Mojang's artifact checksum format.
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zeithrold/block/internal/launcher"
)

type testTransport func(*http.Request) (*http.Response, error)

func (fn testTransport) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func testArtifact(url, body string) launcher.Artifact {
	return launcher.Artifact{URL: url, Size: int64(len(body)), SHA1: fmt.Sprintf("%x", sha1.Sum([]byte(body)))} // #nosec G401 -- Fixture checksum.
}

func TestCreatePublishesCompleteNamedGamesAndReusesDownloads(t *testing.T) {
	const (
		clientURL = "https://example.test/client.jar"
		indexURL  = "https://example.test/index.json"
		modURL    = "https://example.test/maven/io/test/loader/1/loader-1.jar"
	)
	client := testArtifact(clientURL, "verified client")
	asset := testArtifact("", "verified asset")
	indexBody := fmt.Sprintf(`{"objects":{"resource":{"hash":%q,"size":%d}}}`, asset.SHA1, asset.Size)
	index := testArtifact(indexURL, indexBody)
	index.ID = "fixture"
	vanilla := launcher.Manifest{ID: "1.20.1", Type: "release", MainClass: "test.Main", AssetIndex: index}
	vanilla.Downloads.Client = &client
	raw, err := json.Marshal(vanilla)
	if err != nil {
		t.Fatal(err)
	}
	descriptor := testArtifact("https://example.test/version.json", string(raw))
	catalogBody := fmt.Sprintf(`{"versions":[{"id":"1.20.1","type":"release","url":%q,"sha1":%q}]}`, descriptor.URL, descriptor.SHA1)
	var clients, assets atomic.Int32
	var failLoader atomic.Bool
	failLoader.Store(true)
	catalog := Catalog{client: &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
		status := http.StatusOK
		var body string
		switch req.URL.String() {
		case mojangCatalog:
			body = catalogBody
		case descriptor.URL:
			body = string(raw)
		case clientURL:
			clients.Add(1)
			body = "verified client"
		case indexURL:
			body = indexBody
		case "https://resources.download.minecraft.net/" + asset.SHA1[:2] + "/" + asset.SHA1:
			assets.Add(1)
			body = "verified asset"
		case fabricMeta + "/v2/versions/loader/1.20.1/1/profile/json":
			body = `{"id":"fabric-1","inheritsFrom":"1.20.1","mainClass":"test.Fabric","libraries":[{"name":"io.test:loader:1","url":"https://example.test/maven/"}]}`
		case modURL:
			if failLoader.Load() {
				status = http.StatusServiceUnavailable
			}
			body = "loader library"
		default:
			t.Errorf("unexpected download %s", req.URL)
			status = http.StatusNotFound
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	workspace := launcher.NewWorkspace(t.TempDir())
	create := func(request Request) error {
		ctx := t.Context()
		plan, err := catalog.PlanCreate(ctx, workspace, request)
		if err != nil {
			return err
		}
		base, err := catalog.PrepareBase(ctx, plan)
		if err != nil {
			return err
		}
		loader, err := catalog.PrepareLoader(ctx, plan, base)
		if err != nil {
			return err
		}
		return catalog.PublishCreate(ctx, plan, base, loader, func(publish func() error) error { return publish() })
	}
	if err := create(Request{Name: "vanilla", Version: "1.20.1"}); err != nil {
		t.Fatal(err)
	}
	fabric := Request{Name: "fabric", Version: "1.20.1", ModLoader: "fabric-1"}
	if err := create(fabric); err == nil || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatalf("expected a failed loader download, got %v", err)
	}
	found, err := workspace.Discover()
	if err != nil || len(found) != 1 || found[0].ID != "vanilla" {
		t.Fatalf("failed installation appeared as a game: %+v, %v", found, err)
	}
	if _, err := os.Stat(filepath.Join(workspace.Root(), "versions", "fabric")); !os.IsNotExist(err) {
		t.Fatalf("failed installation left a final directory: %v", err)
	}
	failLoader.Store(false)
	if err := create(fabric); err != nil {
		t.Fatal(err)
	}
	found, err = workspace.Discover()
	if err != nil || len(found) != 2 || found[0].ID != "fabric" || found[1].ID != "vanilla" {
		t.Fatalf("unexpected discovery: %+v, %v", found, err)
	}
	data, err := os.ReadFile(filepath.Join(workspace.Root(), "versions", "fabric", "fabric.json"))
	if err != nil {
		t.Fatal(err)
	}
	var result launcher.Manifest
	if err := json.Unmarshal(data, &result); err != nil || result.Block == nil ||
		result.Block.ModLoader != "fabric-1" || result.MainClass != "test.Fabric" || result.InheritsFrom != "" {
		t.Fatalf("unexpected installed version: %+v, %v", result, err)
	}
	if clients.Load() != 1 || assets.Load() != 1 {
		t.Fatalf("shared downloads were fetched again: %d clients, %d assets", clients.Load(), assets.Load())
	}
	if err := create(fabric); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("a duplicate game should report a name conflict: %v", err)
	}
}

func TestImportPublishesWithPackFilesOnlyAfterSuccess(t *testing.T) {
	const address = "https://example.test/pack-base.jar"
	version := launcher.Manifest{ID: "1.21.1", Type: "release", MainClass: "test.Main"}
	clientFile := testArtifact(address, "Minecraft client")
	version.Downloads.Client = &clientFile
	raw, err := json.Marshal(version)
	if err != nil {
		t.Fatal(err)
	}
	descriptor := testArtifact("https://example.test/pack-base.json", string(raw))
	catalog := Catalog{client: &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
		var data string
		switch req.URL.String() {
		case mojangCatalog:
			data = fmt.Sprintf(`{"versions":[{"id":"1.21.1","url":%q,"sha1":%q}]}`, descriptor.URL, descriptor.SHA1)
		case descriptor.URL:
			data = string(raw)
		case address:
			data = "Minecraft client"
		default:
			return nil, fmt.Errorf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}}

	dir := t.TempDir()
	w := launcher.NewWorkspace(dir)
	spec := Request{Name: "fixture", Version: "1.21.1"}
	pack := launcher.Modpack{Source: "modrinth", Name: "Fixture", Version: "1"}
	plan, err := catalog.PlanCreate(t.Context(), w, spec)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := catalog.PrepareBase(t.Context(), plan)
	if err != nil {
		t.Fatal(err)
	}
	publish := func(install func(context.Context, *os.Root) error) error {
		return catalog.PublishImport(t.Context(), plan, jar, launcher.Manifest{}, pack, install, func(write func() error) error { return write() })
	}
	write := func(ctx context.Context, root *os.Root) error {
		if err := root.Mkdir("mods", 0o700); err != nil {
			return err
		}
		return root.WriteFile(filepath.Join("mods", "jar-fixture.jar"), []byte("supplement"), 0o600)
	}
	if err := publish(write); err == nil || !strings.Contains(err.Error(), "isolated") {
		t.Fatalf("pack was accepted in shared mode: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "block.toml"), []byte("[launch]\ndata_mode='isolated'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err = publish(func(ctx context.Context, root *os.Root) error {
		if err := write(ctx, root); err != nil {
			return err
		}
		return errors.New("test extraction failure")
	})
	if err == nil || !strings.Contains(err.Error(), "test extraction failure") {
		t.Fatalf("stage error was not returned: %v", err)
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "versions", spec.Name)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed import published a version directory: %v", err)
	}
	if err := publish(write); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(w.Root(), "versions", spec.Name)
	directory, err := os.OpenRoot(base)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = directory.Close() }()
	data, err := directory.ReadFile(spec.Name + ".json")
	var result launcher.Manifest
	if err != nil || json.Unmarshal(data, &result) != nil || result.Block == nil || result.Block.Modpack == nil ||
		*result.Block.Modpack != pack {
		t.Fatalf("missing pack provenance in the published version: %v", err)
	}
	if got, err := directory.ReadFile(filepath.Join("mods", "jar-fixture.jar")); err != nil || string(got) != "supplement" {
		t.Fatalf("missing staged mod: %v", err)
	}
}

func TestOptiFineCompatibility(t *testing.T) {
	catalog := []byte(`<tr><td><a href="changelog?f=OptiFine_1.20.1_HD_U_I6.jar">Changelog</a></td><td>Forge 47.2.18</td></tr>
<tr><td><a href="changelog?f=OptiFine_1.20.1_HD_U_I5.jar">Changelog</a></td><td>Forge 47.0.35</td></tr>
<tr><td><a href="changelog?f=OptiFine_1.20.1_HD_U_I7_pre1.jar">Changelog</a></td><td>Forge N/A</td></tr>`)
	releases := parseOptiFineVersions(catalog, "1.20.1", Loader{Kind: "forge", Version: "47.2.18"})
	if len(releases) != 1 || releases[0].Build != "HD_U_I6" {
		t.Fatalf("unexpected Forge pairings: %+v", releases)
	}
	releases = parseOptiFineVersions(catalog, "1.20.1", Loader{Kind: "none"})
	if len(releases) != 3 {
		t.Fatalf("unexpected standalone builds: %+v", releases)
	}
}

func TestInspectOptiFineReadsBuildFromJar(t *testing.T) {
	class := optiFineClass(t)
	var data bytes.Buffer
	jar := zip.NewWriter(&data)
	entry, err := jar.Create("net/optifine/Config.class")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(class); err != nil {
		t.Fatal(err)
	}
	if err := jar.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "renamed.jar")
	if err := os.WriteFile(path, data.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := inspectOptiFine(path)
	if err != nil || info.minecraft != "1.20.1" || info.build != "HD_U_I6" {
		t.Fatalf("unexpected build from JAR: %+v, %v", info, err)
	}
	if _, err := classConstants(class[:len(class)-1]); err == nil {
		t.Fatal("truncated class accepted")
	}

	dir := t.TempDir()
	workspace := launcher.NewWorkspace(dir)
	catalog := Catalog{client: &http.Client{Transport: testTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != optiFineDownloads {
			t.Fatalf("unexpected download %s", req.URL)
		}
		body := `<tr><td>OptiFine_1.20.1_HD_U_I6.jar</td><td>Forge 47.2.18</td></tr>`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	request := Request{Version: "1.20.1", OptiFine: "I6", OptiFineJar: path}
	forge := Loader{Kind: "forge", Version: "47.2.18"}
	if _, err := catalog.prepareOptiFine(t.Context(), workspace, request, forge); err == nil {
		t.Fatal("OptiFine mod was accepted in shared mode")
	}
	if err := os.WriteFile(filepath.Join(dir, "block.toml"), []byte("[launch]\ndata_mode='isolated'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := catalog.prepareOptiFine(t.Context(), workspace, request, forge); err != nil {
		t.Fatal(err)
	}
	forge.Version = "47.0.35"
	if _, err := catalog.prepareOptiFine(t.Context(), workspace, request, forge); err == nil {
		t.Fatal("OptiFine accepted a different Forge pairing")
	}
}

func optiFineClass(t *testing.T) []byte {
	t.Helper()
	var buffer bytes.Buffer
	encode := func(values ...uint16) {
		for _, value := range values {
			if err := binary.Write(&buffer, binary.BigEndian, value); err != nil {
				t.Fatal(err)
			}
		}
	}
	utf := func(value string) {
		buffer.WriteByte(1)
		encode(uint16(len(value))) // #nosec G115 -- Test fixture uses short static identifiers.
		buffer.WriteString(value)
	}
	encode(0xcafe, 0xbabe, 0, 61, 12)
	for _, text := range []string{"MC_VERSION", "OF_EDITION", "OF_RELEASE", "Ljava/lang/String;", "ConstantValue", "1.20.1", "HD_U", "I6"} {
		utf(text)
	}
	for _, ref := range []uint16{6, 7, 8} {
		buffer.WriteByte(8)
		encode(ref)
	}
	encode(0, 0, 0, 0, 3)
	for i := uint16(1); i <= 3; i++ {
		encode(0, i, 4, 1, 5, 0, 2, i+8)
	}
	return buffer.Bytes()
}

func TestCanceledCatalog(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := NewCatalog().Versions(ctx)
	if err == nil {
		t.Fatal("canceled request succeeded")
	}
}
