package modpack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

const modrinthHashLookup = "https://api.modrinth.com/v2/version_files"

type modrinthArtifact struct {
	URL    string
	Size   int64
	Hashes struct{ SHA1 string }
}

func (p Plan) prepareSupplements(ctx context.Context, root *os.Root, filesDir string, client *http.Client, dryRun bool, results []fileResult) error {
	eligible := make([]int, 0)
	byHash := make(map[string][]int)
	var hashes []string
	for i, f := range p.files {
		if results[i].ready || results[i].planned || f.path == "" || f.hashes.key() == "" {
			continue
		}
		eligible = append(eligible, i)
		if f.hashes.sha1 != "" {
			if len(byHash[f.hashes.sha1]) == 0 {
				hashes = append(hashes, f.hashes.sha1)
			}
			byHash[f.hashes.sha1] = append(byHash[f.hashes.sha1], i)
		}
	}

	const batchSize = 50
	var group errgroup.Group
	group.SetLimit(8)
	for batch := range slices.Chunk(hashes, batchSize) {
		if ctx.Err() != nil {
			break
		}
		candidates, err := lookupModrinth(ctx, client, batch)
		for _, hash := range batch {
			for _, i := range byHash[hash] {
				if err != nil {
					results[i] = results[i].withReason("Modrinth lookup: " + err.Error())
					continue
				}
				f := p.files[i]
				address := matchingModrinthURL(f, candidates[hash].Files)
				if address == "" {
					continue
				}
				if dryRun {
					results[i] = fileResult{planned: true, modrinth: true}
					continue
				}
				group.Go(func() error {
					reason := fetchFile(ctx, root, client, nil, "modrinth", f, address)
					if reason == "" {
						results[i] = fileResult{ready: true, modrinth: true}
					} else {
						results[i] = results[i].withReason("Modrinth: " + reason)
					}
					return nil
				})
			}
		}
	}
	if err := group.Wait(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	var remaining []file
	for _, i := range eligible {
		if !results[i].ready && !results[i].planned {
			remaining = append(remaining, p.files[i])
		}
	}
	if filesDir == "" || len(remaining) == 0 {
		return nil
	}
	local, err := scanManual(ctx, filesDir, remaining)
	if err != nil {
		return err
	}
	defer func() { _ = local.root.Close() }()
	for _, i := range eligible {
		if !results[i].ready && !results[i].planned {
			results[i] = applySupplement(ctx, root, local, p.files[i], dryRun, results[i])
		}
	}
	return nil
}

type modrinthVersion struct {
	Files []modrinthArtifact
}

func lookupModrinth(ctx context.Context, client *http.Client, hashes []string) (map[string]modrinthVersion, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	payload, err := json.Marshal(struct {
		Hashes    []string `json:"hashes"`
		Algorithm string   `json:"algorithm"`
	}{hashes, "sha1"})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, modrinthHashLookup, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zeithrold/block (https://github.com/zeithrold/block)")
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("hash lookup request failed")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hash lookup returned HTTP %d", resp.StatusCode)
	}
	const maxLookup = 8 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxLookup+1))
	var versions map[string]modrinthVersion
	if err != nil || len(data) > maxLookup || json.Unmarshal(data, &versions) != nil {
		return nil, errors.New("invalid hash lookup response")
	}
	return versions, nil
}

func matchingModrinthURL(f file, files []modrinthArtifact) string {
	for _, candidate := range files {
		if f.size != candidate.Size || !strings.EqualFold(f.hashes.sha1, candidate.Hashes.SHA1) ||
			!allowedModrinthURL(candidate.URL, false) {
			continue
		}
		address, err := url.Parse(candidate.URL)
		if err == nil && strings.EqualFold(address.Hostname(), "cdn.modrinth.com") {
			return candidate.URL
		}
	}
	return ""
}
