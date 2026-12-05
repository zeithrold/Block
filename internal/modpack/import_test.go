package modpack

import (
	"archive/zip"
	"context"
	"crypto/sha1" // #nosec G505 -- Fixtures use the two upstream file formats.
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zeithrold/block/internal/curseforge"
)

func TestModrinthSupplementAndClientOverrides(t *testing.T) {
	const content = "the exact version of the mod"
	sums := fixtureChecksums(content)
	index := fmt.Sprintf(`{"formatVersion":1,"game":"minecraft","name":"Fixture Pack","versionId":"2.0","dependencies":{"minecraft":"1.21.1","fabric-loader":"0.16.14"},"files":[
		 {"path":"mods/required.jar","fileSize":%d,"hashes":{"sha1":%q,"sha512":%q},"downloads":[]},
		 {"path":"mods/optional.jar","env":{"client":"optional"}},
		 {"path":"mods/server-only.jar","env":{"client":"unsupported"}}]}`, len(content), sums.sha1, sums.sha512)
	p := openFixture(t, map[string]string{
		"modrinth.index.json": index, "overrides/config/settings.txt": "general",
		"client-overrides/config/settings.txt": "client", "server-overrides/config/server.txt": "server",
	})
	if p.Minecraft != "1.21.1" || p.ModLoader != "fabric-0.16.14" || p.Optional != 1 {
		t.Fatalf("wrong pack metadata: %+v", p)
	}
	plan, err := p.Resolve(t.Context(), "fixture", nil)
	if err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(t.TempDir(), ".minecraft")
	client := emptyModrinthLookup(t)
	_, summary, err := plan.prepare(t.Context(), workspace, "", nil, true, client)
	if err != nil || len(summary.Missing) != 1 || summary.Missing[0].Name != "mods/required.jar" {
		t.Fatalf("wrong dry run: %+v %v", summary, err)
	}
	if _, err := os.Stat(workspace); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run modified the workspace: %v", err)
	}
	local := t.TempDir()
	writeTestFile(t, filepath.Join(local, "required.jar"), "wrong mod")
	_, summary, err = plan.prepare(t.Context(), workspace, local, nil, false, client)
	if err != nil || len(summary.Missing) != 1 || !strings.Contains(summary.Missing[0].Reason, "different size or checksum") {
		t.Fatalf("wrong duplicate did not produce a checksum diagnostic: %+v %v", summary, err)
	}
	writeTestFile(t, filepath.Join(local, "required (1).jar"), content)
	_, summary, err = plan.prepare(t.Context(), workspace, local, nil, false, client)
	if err != nil || summary.Ready != 1 || len(summary.Missing) != 0 {
		t.Fatalf("supplement was not accepted: %+v %v", summary, err)
	}
	// A fresh attempt can reuse the verified cache after the original file moves.
	ready, summary, err := plan.prepare(t.Context(), workspace, "", nil, false, client)
	if err != nil || summary.Ready != 1 || len(summary.Missing) != 0 {
		t.Fatalf("verified cache was not reusable: %+v %v", summary, err)
	}
	dest, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dest.Close() }()
	if err := ready.Install(t.Context(), dest); err != nil {
		t.Fatal(err)
	}
	assertTestFile(t, dest, "mods/required.jar", content)
	assertTestFile(t, dest, "config/settings.txt", "client")
	for _, name := range []string{"mods/optional.jar", "mods/server-only.jar", "config/server.txt"} {
		if _, err := dest.Stat(filepath.FromSlash(name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected client installation file %q: %v", name, err)
		}
	}
}

func TestCurseForgeCollectsRestrictedAndUnavailableFiles(t *testing.T) {
	p := openFixture(t, map[string]string{
		"manifest.json":         `{"manifestType":"minecraftModpack","manifestVersion":1,"name":"Test","version":"1","minecraft":{"version":"1.20.1","modLoaders":[{"id":"forge-47.2.18","primary":true}]},"files":[{"projectID":40,"fileID":101,"required":true},{"projectID":40,"fileID":102},{"projectID":40,"fileID":103,"required":false}],"overrides":"custom"}`,
		"custom/config/one.txt": "pack override",
	})
	const jar = "restricted but manually downloadable jar"
	sum := fixtureChecksums(jar)
	f := curseforge.File{ID: 101, ModID: 40, FileName: "locked.jar", FileLength: int64(len(jar))}
	f.Hashes = append(f.Hashes, struct {
		Algo  int
		Value string
	}{Algo: 1, Value: sum.sha1})
	no := false
	m := curseforge.Mod{ID: 40, ClassID: 6, AllowModDistribution: &no}
	m.Links.WebsiteURL = "https://www.curseforge.com/minecraft/mc-mods/fixture"
	fake := metadataFixture{[]curseforge.File{f}, []curseforge.Mod{m}}
	plan, err := p.Resolve(t.Context(), "fixture", fake)
	if err != nil {
		t.Fatal(err)
	}
	workspace := t.TempDir()
	noMatches := emptyModrinthLookup(t)
	_, summary, err := plan.prepare(t.Context(), workspace, "", nil, false, noMatches)
	if err != nil || len(summary.Missing) != 2 ||
		!strings.Contains(summary.Missing[0].Reason, "restricted") ||
		!strings.Contains(summary.Missing[1].Reason, "unavailable") ||
		summary.Missing[0].Page != "https://www.curseforge.com/minecraft/mc-mods/fixture/files/101" {
		t.Fatalf("wrong supplement report: %+v %v", summary, err)
	}
	local := t.TempDir()
	writeTestFile(t, filepath.Join(local, "renamed.jar"), jar)
	_, summary, err = plan.prepare(t.Context(), workspace, local, nil, false, noMatches)
	if err != nil || summary.Ready != 1 || len(summary.Missing) != 1 ||
		!strings.Contains(summary.Missing[0].Name, "file 102") {
		t.Fatalf("manual supplement should leave only the unavailable item: %+v %v", summary, err)
	}
	if p.ModLoader != "forge-47.2.18" || p.Optional != 1 || len(p.overrides) != 1 {
		t.Fatalf("wrong CurseForge descriptor: %+v", p)
	}
}

func emptyModrinthLookup(t *testing.T) *http.Client {
	t.Helper()
	return &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != modrinthHashLookup {
			t.Errorf("unexpected lookup %s", req.URL)
		}
		return okTestResponse("{}"), nil
	})}
}

func TestModrinthTriesNextDownload(t *testing.T) {
	const body = "verified file"
	f := file{
		path: "mods/test.jar", size: int64(len(body)), hashes: fixtureChecksums(body),
		urls: []string{"https://cdn.modrinth.com/bad", "https://cdn.modrinth.com/good"},
	}
	var requested []string
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requested = append(requested, req.URL.Path)
		data := body
		if req.URL.Path == "/bad" {
			data = "wrong file"
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(data))}, nil
	})}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	result := prepareFile(t.Context(), root, client, curseforge.Client{}, "modrinth", f, false)
	if !result.ready || len(requested) != 2 || !cached(t.Context(), root, f) {
		t.Fatalf("fallback did not yield a verified file: %+v %v", result, requested)
	}
}

func TestArchivePathValidation(t *testing.T) {
	for _, name := range []string{"../outside", "overrides/../outside", "overrides/C:/test", "overrides/a\\b"} {
		t.Run(name, func(t *testing.T) {
			file := zipFixture(t, map[string]string{"manifest.json": minimalManifest, name: "bad"})
			if p, err := Open(file); err == nil {
				_ = p.Close()
				t.Fatal("unsafe archive opened")
			}
		})
	}
	for _, name := range []string{"overrides/Fixture.json", "overrides/fixture.jar/child", "overrides/.block-launch.lock"} {
		t.Run(name, func(t *testing.T) {
			p := openFixture(t, map[string]string{"manifest.json": minimalManifest, name: "bad"})
			if _, err := p.Resolve(t.Context(), "fixture", nil); err == nil {
				t.Fatal("collision with launcher files accepted")
			}
		})
	}
}

const minimalManifest = `{"manifestType":"minecraftModpack","manifestVersion":1,"name":"Fixture","minecraft":{"version":"1.21.1"},"files":[]}`

type metadataFixture struct {
	files []curseforge.File
	mods  []curseforge.Mod
}

func (f metadataFixture) Files(context.Context, []int64) ([]curseforge.File, error) {
	return f.files, nil
}

func (f metadataFixture) Mods(context.Context, []int64) ([]curseforge.Mod, error) { return f.mods, nil }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func fixtureChecksums(body string) checksums {
	first := sha1.Sum([]byte(body)) // #nosec G401 -- Generate a fixture matching the publisher's hash algorithm.
	second := sha512.Sum512([]byte(body))
	return checksums{sha1: hex.EncodeToString(first[:]), sha512: hex.EncodeToString(second[:])}
}

func openFixture(t *testing.T, content map[string]string) *Pack {
	t.Helper()
	pack, err := Open(zipFixture(t, content))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pack.Close() })
	return pack
}

func zipFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "pack.zip")
	f, err := os.Create(name) // #nosec G304 -- The archive lives in the test temporary directory.
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(f)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(writer.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	return name
}

func writeTestFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func assertTestFile(t *testing.T, root *os.Root, name, content string) {
	t.Helper()
	got, err := root.ReadFile(filepath.FromSlash(name))
	if err != nil || string(got) != content {
		t.Fatalf("%s = %q, %v; want %q", name, got, err, content)
	}
}
