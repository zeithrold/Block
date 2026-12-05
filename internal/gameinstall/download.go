package gameinstall

import (
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505 -- Mojang and Maven publish SHA-1 checksums for their artifacts.
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zeithrold/block/internal/launcher"
	"golang.org/x/sync/errgroup"
)

const maxArtifactSize = 1 << 30

type download struct {
	local string
	launcher.Artifact
}

func checkBytes(data []byte, expected launcher.Artifact) error {
	return checkDigest(bytes.NewReader(data), expected)
}

func checkDigest(r io.Reader, expected launcher.Artifact) error {
	hash := sha1.New() // #nosec G401 -- Verify provider-supplied artifact checksums.
	size, err := io.Copy(hash, io.LimitReader(r, maxArtifactSize+1))
	if err != nil {
		return err
	}
	return compareDigest(size, hash.Sum(nil), expected)
}

func compareDigest(size int64, digest []byte, expected launcher.Artifact) error {
	if (size == 0 && expected.SHA1 == "") || size > maxArtifactSize || (expected.Size > 0 && size != expected.Size) {
		return fmt.Errorf("unexpected artifact size %d bytes (expected %d)", size, expected.Size)
	}
	if expected.SHA1 != "" && !strings.EqualFold(hex.EncodeToString(digest), expected.SHA1) {
		return errors.New("artifact SHA-1 did not match its source metadata")
	}
	return nil
}

func (c Catalog) downloadAll(ctx context.Context, root *os.Root, files []download) error {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(16)
	seen := make(map[string]download)
	for _, file := range files {
		if previous, ok := seen[file.local]; ok {
			if previous.SHA1 != "" && file.SHA1 != "" && !strings.EqualFold(previous.SHA1, file.SHA1) {
				return fmt.Errorf("conflicting checksums for %s", file.local)
			}
			continue
		}
		seen[file.local] = file
	}
	for _, file := range seen {
		group.Go(func() error {
			var err error
			for attempt := range 3 {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if attempt > 0 {
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(time.Duration(attempt) * 250 * time.Millisecond):
					}
				}
				err = c.fetch(ctx, root, file)
				if err == nil {
					return nil
				}
			}
			return fmt.Errorf("download %s: %w", file.local, err)
		})
	}
	return group.Wait()
}

func (c Catalog) fetch(ctx context.Context, root *os.Root, file download) error {
	if !filepath.IsLocal(file.local) || file.local == "." || file.Size < 0 || file.Size > maxArtifactSize {
		return fmt.Errorf("invalid artifact destination or size for %q", file.local)
	}
	if existing, err := root.Open(file.local); err == nil {
		err := checkDigest(existing, file.Artifact)
		_ = existing.Close()
		if err == nil {
			return nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	resp, err := c.get(ctx, file.URL)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return writeAtomic(root, file.local, func(output *os.File) error {
		hash := sha1.New() // #nosec G401 -- Verify provider-supplied artifact checksums.
		limit := int64(maxArtifactSize)
		if file.Size > 0 {
			limit = file.Size
		}
		size, err := io.Copy(io.MultiWriter(output, hash), io.LimitReader(resp.Body, limit+1))
		if err != nil {
			return err
		}
		return compareDigest(size, hash.Sum(nil), file.Artifact)
	})
}
