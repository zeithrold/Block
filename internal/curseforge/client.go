package curseforge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const api = "https://api.curseforge.com/v1"

type Client struct {
	http *http.Client
}

type Project struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Summary string `json:"summary"`
}

type authenticatedTransport struct {
	base http.RoundTripper
	key  string
}

func New(key string) (Client, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return Client{}, errors.New("this build has no CurseForge API key")
	}
	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return Client{}, errors.New("standard HTTP transport is unavailable")
	}
	transport := defaultTransport.Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	transport.DialContext = (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	return Client{http: &http.Client{
		Transport: authenticatedTransport{base: transport, key: key},
		CheckRedirect: func(req *http.Request, previous []*http.Request) error {
			if len(previous) >= 10 || !isCurseForgeURL(req.URL) {
				return errors.New("CurseForge redirected outside its API or CDN")
			}
			return nil
		},
	}}, nil
}

func (t authenticatedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Del("x-api-key")
	if isCurseForgeURL(req.URL) {
		req.Header.Set("x-api-key", t.key)
	}
	return t.base.RoundTrip(req)
}

func isCurseForgeURL(uri *url.URL) bool {
	if uri.Scheme != "https" || uri.User != nil || (uri.Port() != "" && uri.Port() != "443") {
		return false
	}
	host := strings.ToLower(uri.Hostname())
	return host == "api.curseforge.com" || host == "forgecdn.net" || strings.HasSuffix(host, ".forgecdn.net")
}

func (c Client) Search(ctx context.Context, query string, limit int) ([]Project, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	params := url.Values{"gameId": {"432"}, "searchFilter": {query}, "pageSize": {strconv.Itoa(limit)}}
	var response struct{ Data []Project }
	if err := c.getJSON(ctx, api+"/mods/search?"+params.Encode(), "search CurseForge", &response); err != nil {
		return nil, err
	}
	if response.Data == nil {
		response.Data = []Project{}
	}
	return response.Data, nil
}

func (c Client) Download(ctx context.Context, projectID, fileID int64, destination string) error {
	return c.DownloadWithCommit(ctx, projectID, fileID, destination, func(publish func() error) error { return publish() })
}

func (c Client) DownloadWithCommit(ctx context.Context, projectID, fileID int64, destination string, commit func(func() error) error) error {
	lookup := fmt.Sprintf("%s/mods/%d/files/%d/download-url", api, projectID, fileID)
	var response struct{ Data string }
	lookupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := c.getJSON(lookupCtx, lookup, "get CurseForge download URL", &response); err != nil {
		return err
	}
	uri, err := url.Parse(response.Data)
	if err != nil || !isCurseForgeURL(uri) {
		return errors.New("CurseForge did not return an approved download URL")
	}
	resp, err := c.get(ctx, uri.String(), "download CurseForge file")
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	file, err := os.CreateTemp(filepath.Dir(destination), ".block-download-*")
	if err != nil {
		return fmt.Errorf("prepare download: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	_, err = io.Copy(file, resp.Body)
	if err = errors.Join(err, file.Close(), ctx.Err()); err != nil {
		return fmt.Errorf("save download: %w", err)
	}
	// Linking the completed file leaves an existing destination intact.
	return commit(func() error {
		if err := os.Link(file.Name(), destination); err != nil {
			return fmt.Errorf("place download: %w", err)
		}
		return nil
	})
}

func (c Client) getJSON(ctx context.Context, endpoint, operation string, result any) error {
	resp, err := c.get(ctx, endpoint, operation)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, result) != nil {
		return fmt.Errorf("%s: invalid response", operation)
	}
	return nil
}

func (c Client) get(ctx context.Context, endpoint, operation string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid request", operation)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%s: request failed", operation)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s: CurseForge returned HTTP %d", operation, resp.StatusCode)
	}
	return resp, nil
}
