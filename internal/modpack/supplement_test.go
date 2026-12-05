package modpack

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/zeithrold/block/internal/curseforge"
)

func TestCurseForgeSupplementsFromModrinthBeforeLocalFiles(t *testing.T) {
	missing := modrinthTestFile("restricted", "use the exact public Modrinth bytes")
	missing.reason = "third-party download is restricted by CurseForge"
	missing.page = "https://www.curseforge.com/minecraft/mc-mods/test/files/1"
	failed := modrinthTestFile("failed", "the CurseForge download returned 404")
	failed.urls = []string{"https://edge.forgecdn.net/failed.jar"}
	good := modrinthTestFile("normal", "the original source works")
	good.urls = []string{"https://edge.forgecdn.net/normal.jar"}
	arbitrary := modrinthTestFile("metadata-mismatch", "no exact candidate within the remote version")
	arbitrary.reason = "third-party download is restricted by CurseForge"
	noHash := file{name: "removed", reason: "the exact CurseForge file is unavailable"}
	p := Plan{pack: &Pack{}, files: []file{missing, failed, good, arbitrary, noHash}}
	p.pack.Source = "curseforge"
	workspace, local := t.TempDir(), t.TempDir()
	writeTestFile(t, filepath.Join(local, "restricted (1).jar"), "use the exact public Modrinth bytes")
	writeTestFile(t, filepath.Join(local, "metadata-mismatch (1).jar"), "no exact candidate within the remote version")

	var lock sync.Mutex
	var downloads []string
	var lookups int
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		lock.Lock()
		defer lock.Unlock()
		if req.Header.Get("x-api-key") != "" {
			t.Error("CurseForge key reached Modrinth")
		}
		send := func(value any) (*http.Response, error) {
			data, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			return okTestResponse(string(data)), nil
		}
		switch req.URL.String() {
		case modrinthHashLookup:
			lookups++
			body := struct {
				Algorithm string
				Hashes    []string
			}{}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return nil, err
			}
			want := []string{missing.hashes.sha1, failed.hashes.sha1, arbitrary.hashes.sha1}
			if req.Method != http.MethodPost || body.Algorithm != "sha1" || !slices.Equal(body.Hashes, want) {
				t.Errorf("wrong request: %+v", body)
			}
			return send(map[string]any{
				missing.hashes.sha1: map[string]any{"files": []any{
					modrinthCandidate(missing.hashes.sha1, missing.size+1, "/wrong-size.jar"),
					modrinthCandidate(good.hashes.sha1, missing.size, "/wrong-hash.jar"),
					modrinthCandidate(missing.hashes.sha1, missing.size, "/exact.jar"),
				}},
				failed.hashes.sha1: map[string]any{"files": []any{
					modrinthCandidate(failed.hashes.sha1, failed.size, "/corrupt.jar"),
				}},
				arbitrary.hashes.sha1: map[string]any{"files": []any{
					modrinthCandidate(good.hashes.sha1, arbitrary.size, "/no-match.jar"),
				}},
			})
		case "https://cdn.modrinth.com/exact.jar":
			downloads = append(downloads, req.URL.Path)
			return okTestResponse("use the exact public Modrinth bytes"), nil
		case "https://cdn.modrinth.com/corrupt.jar":
			downloads = append(downloads, req.URL.Path)
			return okTestResponse("incorrect bytes from a matching descriptor"), nil
		default:
			return nil, fmt.Errorf("unexpected request %s", req.URL)
		}
	})}
	curse := fileDownloadFunc(func(_ context.Context, address string) (io.ReadCloser, error) {
		switch address {
		case "https://edge.forgecdn.net/normal.jar":
			return io.NopCloser(strings.NewReader("the original source works")), nil
		case "https://edge.forgecdn.net/failed.jar":
			return nil, &curseforge.HTTPError{Status: http.StatusNotFound}
		default:
			return nil, fmt.Errorf("unexpected CurseForge request %s", address)
		}
	})
	_, summary, err := p.prepare(t.Context(), workspace, local, curse, false, client)
	if err != nil || summary.Ready != 3 || summary.Modrinth != 1 || len(summary.Missing) != 2 {
		t.Fatalf("unexpected results: %+v %v", summary, err)
	}
	if lookups != 1 || len(downloads) != 2 || !slices.Contains(downloads, "/exact.jar") ||
		!strings.Contains(summary.Missing[0].Reason, "checksum") ||
		!strings.Contains(summary.Missing[1].Reason, "unavailable") {
		t.Fatalf("unexpected fallback: requests %v, summary %+v", downloads, summary)
	}
}

func TestCurseForgeSupplementDryRunAndLookupFailure(t *testing.T) {
	const body = "verified supplement"
	f := modrinthTestFile("manual", body)
	f.reason = "third-party download is restricted by CurseForge"
	p := Plan{pack: &Pack{}, files: []file{f}}
	p.pack.Source = "curseforge"
	workspace := filepath.Join(t.TempDir(), ".minecraft")
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != modrinthHashLookup {
			t.Fatalf("dry run attempted a file download %s", req.URL)
		}
		data, err := json.Marshal(map[string]any{f.hashes.sha1: map[string]any{
			"files": []any{modrinthCandidate(f.hashes.sha1, f.size, "/exact.jar")},
		}})
		if err != nil {
			return nil, err
		}
		return okTestResponse(string(data)), nil
	})}
	_, summary, err := p.prepare(t.Context(), workspace, "", nil, true, client)
	if err != nil || summary.Downloads != 1 || summary.Modrinth != 1 || len(summary.Missing) != 0 {
		t.Fatalf("unexpected dry run: %+v %v", summary, err)
	}
	offline := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: http.NoBody}, nil
	})}
	local := t.TempDir()
	writeTestFile(t, filepath.Join(local, "renamed.jar"), body)
	_, summary, err = p.prepare(t.Context(), workspace, local, nil, false, offline)
	if err != nil || summary.Ready != 1 || summary.Modrinth != 0 || len(summary.Missing) != 0 {
		t.Fatalf("a lookup failure prevented manual recovery: %+v %v", summary, err)
	}
}

func modrinthTestFile(name, body string) file {
	hash := fixtureChecksums(body)
	return file{name: name, path: "mods/" + name + ".jar", size: int64(len(body)), hashes: checksums{sha1: hash.sha1}}
}

func modrinthCandidate(hash string, size int64, path string) map[string]any {
	return map[string]any{
		"url": "https://cdn.modrinth.com" + path, "size": size,
		"hashes": map[string]string{"sha1": hash},
	}
}

func okTestResponse(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
}

type fileDownloadFunc func(context.Context, string) (io.ReadCloser, error)

func (f fileDownloadFunc) OpenFile(ctx context.Context, address string) (io.ReadCloser, error) {
	return f(ctx, address)
}

func TestModrinthSupplementAfterStaleManifestURL(t *testing.T) {
	const body = "same artifact published at another Modrinth URL"
	f := modrinthTestFile("relocated", body)
	f.hashes = fixtureChecksums(body)
	f.urls = []string{"https://cdn.modrinth.com/stale.jar"}
	p := Plan{pack: &Pack{}, files: []file{f}}
	p.pack.Source = "modrinth"
	var requests []string
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.URL.String())
		switch req.URL.String() {
		case f.urls[0]:
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		case modrinthHashLookup:
			data, err := json.Marshal(map[string]any{f.hashes.sha1: map[string]any{
				"files": []any{modrinthCandidate(f.hashes.sha1, f.size, "/current.jar")},
			}})
			if err != nil {
				return nil, err
			}
			return okTestResponse(string(data)), nil
		case "https://cdn.modrinth.com/current.jar":
			return okTestResponse(body), nil
		default:
			return nil, fmt.Errorf("unexpected request %s", req.URL)
		}
	})}
	_, summary, err := p.prepare(t.Context(), t.TempDir(), "", nil, false, client)
	want := []string{f.urls[0], modrinthHashLookup, "https://cdn.modrinth.com/current.jar"}
	if err != nil || summary.Ready != 1 || summary.Modrinth != 1 || !slices.Equal(requests, want) {
		t.Fatalf("stale Modrinth download was not recovered: %+v, %v, %v", summary, requests, err)
	}
}
