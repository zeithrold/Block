package curseforge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type File struct {
	ID           int64
	ModID        int64
	FileName     string
	FileLength   int64
	DownloadURL  string
	IsAvailable  *bool
	IsServerPack bool
	Hashes       []struct {
		Algo  int
		Value string
	}
}

type Mod struct {
	ID                   int64
	ClassID              int
	Name                 string
	AllowModDistribution *bool
	Links                struct{ WebsiteURL string }
}

func (c Client) Files(ctx context.Context, ids []int64) ([]File, error) {
	var response struct{ Data []File }
	err := c.lookup(ctx, "/mods/files", map[string][]int64{"fileIds": ids}, &response)
	return response.Data, err
}

func (c Client) Mods(ctx context.Context, ids []int64) ([]Mod, error) {
	var response struct{ Data []Mod }
	err := c.lookup(ctx, "/mods", map[string][]int64{"modIds": ids}, &response)
	return response.Data, err
}

func (c Client) OpenFile(ctx context.Context, address string) (io.ReadCloser, error) {
	uri, err := url.Parse(address)
	if err != nil || !isCurseForgeURL(uri) {
		return nil, errors.New("CurseForge returned an invalid file URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download CurseForge file: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, &HTTPError{Status: resp.StatusCode}
	}
	return resp.Body, nil
}

type HTTPError struct{ Status int }

func (e *HTTPError) Error() string {
	return fmt.Sprintf("CurseForge returned HTTP %d", e.Status)
}

func (c Client) lookup(ctx context.Context, endpoint string, input, output any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api+endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("look up CurseForge pack files: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return &HTTPError{Status: resp.StatusCode}
	}
	const maxMetadata = 16 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMetadata+1))
	if err != nil || len(data) > maxMetadata || json.Unmarshal(data, output) != nil {
		return errors.New("invalid CurseForge pack metadata")
	}
	return nil
}
