package modpack

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/zeithrold/block/internal/curseforge"
	"golang.org/x/sync/errgroup"
)

type Missing struct {
	Name     string
	Page     string
	Checksum string
	Reason   string
}

type Summary struct {
	Ready, Downloads int
	Modrinth         int
	Missing          []Missing
}

type Prepared struct {
	plan      Plan
	workspace string
}

type curseForgeDownloader interface {
	OpenFile(context.Context, string) (io.ReadCloser, error)
}

func (p Plan) Prepare(ctx context.Context, workspace, filesDir string, client curseforge.Client, dryRun bool) (Prepared, Summary, error) {
	return p.prepare(ctx, workspace, filesDir, client, dryRun, newModrinthHTTP())
}

func newModrinthHTTP() *http.Client {
	return &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 6 || !allowedModrinthURL(request.URL.String(), true) {
				return errors.New("modpack file redirected outside the supported download domains")
			}
			return nil
		},
	}
}

func (p Plan) prepare(ctx context.Context, workspace, filesDir string, client curseForgeDownloader, dryRun bool, httpClient *http.Client) (Prepared, Summary, error) {
	root, err := cacheRoot(workspace, dryRun)
	if err != nil {
		return Prepared{}, Summary{}, err
	}
	if root != nil {
		defer func() { _ = root.Close() }()
	}
	results := make([]fileResult, len(p.files))
	var group errgroup.Group
	group.SetLimit(8)
	for i, f := range p.files {
		group.Go(func() error {
			results[i] = prepareFile(ctx, root, httpClient, client, p.pack.Source, f, dryRun)
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return Prepared{}, Summary{}, err
	}
	if err := p.prepareSupplements(ctx, root, filesDir, httpClient, dryRun, results); err != nil {
		return Prepared{}, Summary{}, err
	}
	if err := ctx.Err(); err != nil {
		return Prepared{}, Summary{}, err
	}

	var summary Summary
	for i, result := range results {
		if result.modrinth {
			summary.Modrinth++
		}
		switch {
		case result.ready:
			summary.Ready++
		case result.planned:
			summary.Downloads++
		default:
			f := p.files[i]
			summary.Missing = append(summary.Missing, Missing{Name: f.name, Page: f.page, Checksum: f.hashes.key(), Reason: result.reason})
		}
	}
	if dryRun || len(summary.Missing) != 0 {
		return Prepared{}, summary, nil
	}
	return Prepared{plan: p, workspace: workspace}, summary, nil
}

type fileResult struct {
	ready, planned, modrinth bool
	reason                   string
}

func cacheRoot(workspace string, dryRun bool) (*os.Root, error) {
	if !dryRun {
		if err := os.MkdirAll(workspace, 0o700); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(workspace)
	if dryRun && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return root, err
}

func prepareFile(ctx context.Context, root *os.Root, httpClient *http.Client, client curseForgeDownloader, provider string, f file, dryRun bool) fileResult {
	if f.path == "" || f.hashes.key() == "" {
		return fileResult{reason: f.reason}
	}
	if cached(ctx, root, f) {
		return fileResult{ready: true}
	}
	if len(f.urls) == 0 {
		return fileResult{reason: f.reason}
	}
	if dryRun {
		return fileResult{planned: true}
	}
	var reason string
	for _, address := range f.urls {
		reason = fetchFile(ctx, root, httpClient, client, provider, f, address)
		if reason == "" {
			return fileResult{ready: true}
		}
	}
	return fileResult{reason: reason}
}

func applySupplement(ctx context.Context, root *os.Root, local manualFiles, f file, dryRun bool, result fileResult) fileResult {
	if name, ok := local.byDigest[f.hashes.key()]; ok {
		if err := useSupplement(ctx, root, local.root, name, f, dryRun); err == nil {
			return fileResult{ready: true}
		} else {
			return result.withReason("supplementary file: " + err.Error())
		}
	}
	if local.hasWrongFile(f) {
		return result.withReason("the supplied file has a different size or checksum")
	}
	return result
}

func (r fileResult) withReason(reason string) fileResult {
	if r.reason == "" {
		r.reason = reason
	} else if reason != "" {
		r.reason += ". " + reason
	}
	return r
}

func useSupplement(ctx context.Context, cache, local *os.Root, name string, f file, dryRun bool) error {
	reader, err := local.Open(name)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	if dryRun {
		return copyVerified(ctx, io.Discard, reader, f)
	}
	return writeAtomic(cache, cachePath(f), func(dst io.Writer) error {
		return copyVerified(ctx, dst, reader, f)
	})
}

func fetchFile(ctx context.Context, root *os.Root, httpClient *http.Client, client curseForgeDownloader, provider string, f file, address string) string {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	var reader io.ReadCloser
	var err error
	if provider == "curseforge" {
		reader, err = client.OpenFile(ctx, address)
	} else {
		reader, err = openModrinthFile(ctx, httpClient, address)
	}
	if err != nil {
		var timeout net.Error
		var status *curseforge.HTTPError
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.As(err, &timeout) && timeout.Timeout():
			return "download timed out. Retry the import"
		case errors.As(err, &status) && (status.Status == http.StatusNotFound || status.Status == http.StatusGone):
			return "the exact file is no longer available at its download URL"
		case errors.As(err, &status) && status.Status == http.StatusForbidden:
			return "the download was refused. Obtain the exact file manually"
		case errors.As(err, &status):
			return fmt.Sprintf("download returned HTTP %d", status.Status)
		default:
			return "download request failed. Retry the import"
		}
	}
	defer func() { _ = reader.Close() }()
	err = writeAtomic(root, cachePath(f), func(dst io.Writer) error {
		return copyVerified(ctx, dst, reader, f)
	})
	if err != nil && !cached(ctx, root, f) {
		return "could not save verified download: " + err.Error()
	}
	return ""
}

func openModrinthFile(ctx context.Context, client *http.Client, address string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, &curseforge.HTTPError{Status: resp.StatusCode}
	}
	return resp.Body, nil
}

func (p Prepared) Install(ctx context.Context, target *os.Root) error {
	root, err := os.OpenRoot(p.workspace)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for _, f := range p.plan.files {
		if err := installDownload(ctx, root, target, f); err != nil {
			return fmt.Errorf("install %s: %w", f.name, err)
		}
	}
	for _, o := range p.plan.pack.overrides {
		if err := installOverride(ctx, target, o); err != nil {
			return fmt.Errorf("extract %s: %w", o.path, err)
		}
	}
	return nil
}

func installDownload(ctx context.Context, cache, target *os.Root, f file) error {
	src, err := cache.Open(cachePath(f))
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	return writeAtomic(target, filepath.FromSlash(f.path), func(dst io.Writer) error {
		return copyVerified(ctx, dst, src, f)
	})
}

func installOverride(ctx context.Context, root *os.Root, o override) error {
	reader, err := o.entry.Open()
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	return writeAtomic(root, filepath.FromSlash(o.path), func(dst io.Writer) error {
		size := int64(o.entry.UncompressedSize64) // #nosec G115 -- The archive reader validates the per-file limit.
		n, err := io.Copy(dst, io.LimitReader(contextReader{ctx, reader}, size+1))
		if err != nil {
			return err
		}
		if n != size {
			return errors.New("override size differs from the archive header")
		}
		return nil
	})
}
