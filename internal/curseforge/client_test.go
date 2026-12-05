package curseforge

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDownloadAuthenticatesOnlyCurseForge(t *testing.T) {
	client, err := New("synthetic$key")
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	foreign := false
	client.http.Transport = authenticatedTransport{key: "synthetic$key", base: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls = append(calls, req.URL.Host)
		if req.Header.Get("x-api-key") != "synthetic$key" {
			t.Fatal("expected API key on a CurseForge request")
		}
		status, body, location := http.StatusOK, "", ""
		switch req.URL.Host {
		case "api.curseforge.com":
			body = `{"data":"https://edge.forgecdn.net/files/example.jar"}`
		case "edge.forgecdn.net":
			status, location = http.StatusFound, "https://mediafilez.forgecdn.net/files/example.jar"
			if foreign {
				location = "https://forgecdn.net.example.org/files/example.jar"
			}
		case "mediafilez.forgecdn.net":
			body = "synthetic archive"
		default:
			t.Fatalf("unexpected outbound request to %s", req.URL.Host)
		}
		header := make(http.Header)
		if location != "" {
			header.Set("Location", location)
		}
		return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	output := filepath.Join(t.TempDir(), "mod.jar")
	if err := client.Download(context.Background(), 1, 2, output); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(output) // #nosec G304 -- output is a path in the test temporary directory.
	if err != nil || string(data) != "synthetic archive" || len(calls) != 3 {
		t.Fatalf("unexpected download result: %q, %v, %v", data, err, calls)
	}
	if err := client.Download(context.Background(), 1, 2, output); err == nil {
		t.Fatal("an existing output file was overwritten")
	}
	foreign, calls = true, nil
	if err := client.Download(context.Background(), 1, 2, output); err == nil || len(calls) != 2 {
		t.Fatalf("foreign redirect was not stopped: %v, %v", err, calls)
	}
}

func TestTransportStripsCredentialFromUntrustedRequest(t *testing.T) {
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://edge.forgecdn.net/file", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("x-api-key", "synthetic")
	transport := authenticatedTransport{key: "synthetic", base: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("x-api-key") != "" {
			t.Fatal("credential was sent over HTTP")
		}
		return nil, fmt.Errorf("stop test request")
	})}
	resp, _ := transport.RoundTrip(request)
	if resp != nil {
		_ = resp.Body.Close()
	}
}
