package modpack

import (
	"context"
	"crypto/md5" // #nosec G501 -- Some CurseForge files publish only an MD5 checksum.
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- CurseForge and Modrinth publish SHA-1 checksums.
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func validDigest(s string, length int) bool {
	_, err := hex.DecodeString(s)
	return len(s) == length && err == nil
}

func (s checksums) key() string {
	switch {
	case s.sha512 != "":
		return "sha512-" + s.sha512
	case s.sha1 != "":
		return "sha1-" + s.sha1
	case s.md5 != "":
		return "md5-" + s.md5
	default:
		return ""
	}
}

type digestWriters struct {
	actual map[string]hash.Hash
}

func newDigests(expected checksums) digestWriters {
	d := digestWriters{actual: make(map[string]hash.Hash)}
	if expected.sha512 != "" {
		d.actual["sha512"] = sha512.New()
	}
	if expected.sha1 != "" {
		d.actual["sha1"] = sha1.New() // #nosec G401 -- Verify the provider's published checksum.
	}
	if expected.md5 != "" {
		d.actual["md5"] = md5.New() // #nosec G401 -- Verify the provider's published checksum.
	}
	return d
}

func (d digestWriters) writer(dst io.Writer) io.Writer {
	writers := []io.Writer{dst}
	for _, h := range d.actual {
		writers = append(writers, h)
	}
	return io.MultiWriter(writers...)
}

func (d digestWriters) sums() checksums {
	digest := func(algorithm string) string {
		if h := d.actual[algorithm]; h != nil {
			return hex.EncodeToString(h.Sum(nil))
		}
		return ""
	}
	return checksums{sha512: digest("sha512"), sha1: digest("sha1"), md5: digest("md5")}
}

func (expected checksums) matches(actual checksums) bool {
	return expected.key() != "" &&
		(expected.sha512 == "" || expected.sha512 == actual.sha512) &&
		(expected.sha1 == "" || expected.sha1 == actual.sha1) &&
		(expected.md5 == "" || expected.md5 == actual.md5)
}

func cachePath(f file) string {
	return filepath.Join(".block", "modpack-files", f.hashes.key())
}

func copyVerified(ctx context.Context, dst io.Writer, src io.Reader, f file) error {
	d := newDigests(f.hashes)
	size, err := io.Copy(d.writer(dst), io.LimitReader(contextReader{ctx, src}, f.size+1))
	if err != nil {
		return err
	}
	if size != f.size || !f.hashes.matches(d.sums()) {
		return errors.New("file size or checksum did not match the modpack")
	}
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func cached(ctx context.Context, root *os.Root, f file) bool {
	if root == nil || f.hashes.key() == "" {
		return false
	}
	reader, err := root.Open(cachePath(f))
	if err != nil {
		return false
	}
	defer func() { _ = reader.Close() }()
	return copyVerified(ctx, io.Discard, reader, f) == nil
}

func writeAtomic(root *os.Root, target string, write func(io.Writer) error) error {
	dir := filepath.Dir(target)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp := filepath.Join(dir, ".block-import-"+rand.Text())
	out, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	if err := errors.Join(write(out), out.Close()); err != nil {
		return err
	}
	return root.Rename(temp, target)
}

type manualFiles struct {
	root      *os.Root
	byDigest  map[string]string
	filenames map[string]bool
}

func scanManual(ctx context.Context, dir string, files []file) (manualFiles, error) {
	if dir == "" {
		return manualFiles{}, nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return manualFiles{}, fmt.Errorf("open supplementary files directory: %w", err)
	}
	result := manualFiles{root: root, byDigest: make(map[string]string), filenames: make(map[string]bool)}
	if err := result.scan(ctx, files); err != nil {
		_ = root.Close()
		return manualFiles{}, err
	}
	return result, nil
}

func (m manualFiles) scan(ctx context.Context, files []file) error {
	bySize := make(map[int64]checksums)
	for _, f := range files {
		if f.hashes.key() == "" {
			continue
		}
		s := bySize[f.size]
		if f.hashes.sha512 != "" {
			s.sha512 = f.hashes.sha512
		}
		if f.hashes.sha1 != "" {
			s.sha1 = f.hashes.sha1
		}
		if f.hashes.md5 != "" {
			s.md5 = f.hashes.md5
		}
		bySize[f.size] = s
	}
	entries, err := fs.ReadDir(m.root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list supplementary files: %w", err)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !entry.Type().IsRegular() {
			continue
		}
		m.filenames[strings.ToLower(entry.Name())] = true
		info, err := entry.Info()
		if err != nil {
			return err
		}
		wanted, ok := bySize[info.Size()]
		if !ok || !info.Mode().IsRegular() {
			continue
		}
		d, err := manualDigests(ctx, m.root, entry.Name(), info.Size(), wanted)
		if err != nil {
			return fmt.Errorf("read supplementary file %q: %w", entry.Name(), err)
		}
		for algorithm, digest := range map[string]string{"sha512": d.sha512, "sha1": d.sha1, "md5": d.md5} {
			if digest != "" {
				m.byDigest[algorithm+"-"+digest] = entry.Name()
			}
		}
	}
	return nil
}

func manualDigests(ctx context.Context, root *os.Root, name string, size int64, expected checksums) (checksums, error) {
	reader, err := root.Open(name)
	if err != nil {
		return checksums{}, err
	}
	defer func() { _ = reader.Close() }()
	d := newDigests(expected)
	count, err := io.Copy(d.writer(io.Discard), io.LimitReader(contextReader{ctx, reader}, size+1))
	if err != nil {
		return checksums{}, err
	}
	if count != size {
		return checksums{}, errors.New("file changed during the scan")
	}
	return d.sums(), nil
}

func (m manualFiles) hasWrongFile(f file) bool {
	return m.filenames[strings.ToLower(path.Base(f.path))]
}
