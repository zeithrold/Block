package launcher

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (p Plan) prepareFiles(ctx context.Context, natives string) error {
	root, err := os.OpenRoot(p.workspace.Root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for _, asset := range p.assets {
		if err := ctx.Err(); err != nil {
			return err
		}
		dest, err := filepath.Rel(p.workspace.Root, asset.Dest)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, filepath.FromSlash(asset.Name))
		if err := copyAsset(root, asset.Source, target); err != nil {
			return fmt.Errorf("prepare legacy asset %q: %w", asset.Name, err)
		}
	}
	nativeRoot, err := os.OpenRoot(natives)
	if err != nil {
		return err
	}
	defer func() { _ = nativeRoot.Close() }()
	for _, archive := range p.natives {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := extractNatives(root, nativeRoot, archive); err != nil {
			return fmt.Errorf("extract natives from %s: %w", archive.Path, err)
		}
	}
	return nil
}

func copyAsset(root *os.Root, source, target string) error {
	info, err := root.Stat(target)
	if err == nil {
		if !info.Mode().IsRegular() {
			return errors.New("asset destination must be a regular file")
		}
		return nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	dir := filepath.Dir(target)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	input, err := root.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	temp := filepath.Join(dir, ".block-"+rand.Text())
	output, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	_, err = io.Copy(output, input)
	if err := errors.Join(err, output.Close()); err != nil {
		return err
	}
	// Link publishes the file atomically without replacing another launcher's copy.
	if err := root.Link(temp, target); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func extractNatives(source, dest *os.Root, archive nativeArchive) error {
	file, err := source.Open(archive.Path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	z, err := zip.NewReader(file, info.Size())
	if err != nil {
		return err
	}
	for _, entry := range z.File {
		if entry.FileInfo().IsDir() || excludedNative(entry.Name, archive.Exclude) {
			continue
		}
		if !fs.ValidPath(entry.Name) || entry.Name == "." || !filepath.IsLocal(filepath.FromSlash(entry.Name)) ||
			strings.ContainsAny(entry.Name, "\\:") || !entry.Mode().IsRegular() {
			return fmt.Errorf("invalid native archive entry %q", entry.Name)
		}
		if err := extractEntry(dest, entry); err != nil {
			return err
		}
	}
	return nil
}

func excludedNative(name string, prefixes []string) bool {
	if strings.HasPrefix(name, "META-INF/") {
		return true
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func extractEntry(dest *os.Root, entry *zip.File) error {
	name := filepath.FromSlash(entry.Name)
	if err := dest.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	reader, err := entry.Open()
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	writer, err := dest.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	const maxNative = 128 << 20
	written, err := io.CopyN(writer, reader, maxNative+1)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if written > maxNative {
		err = fmt.Errorf("native archive entry %q is too large", entry.Name)
	}
	return errors.Join(err, writer.Close())
}
