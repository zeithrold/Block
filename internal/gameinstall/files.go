package gameinstall

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func writeAtomic(root *os.Root, target string, write func(*os.File) error) error {
	dir := filepath.Dir(target)
	if err := root.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	temp := filepath.Join(dir, ".block-"+rand.Text())
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	err = write(file)
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return root.Rename(temp, target)
}

func writeData(root *os.Root, path string, data []byte) error {
	return writeAtomic(root, path, func(file *os.File) error {
		_, err := file.Write(data)
		return err
	})
}

func readFile(root *os.Root, path string, limit int64) ([]byte, error) {
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s exceeds the expected size", path)
	}
	return data, nil
}

func copyInto(root *os.Root, source, target string) error {
	file, err := root.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	return writeAtomic(root, target, func(output *os.File) error {
		_, err := io.Copy(output, file)
		return err
	})
}

func copyGenerated(root *os.Root, source, target string) error {
	if _, err := root.Stat(target); errors.Is(err, fs.ErrNotExist) {
		return copyInto(root, source, target)
	} else if err != nil {
		return err
	}
	generated, err := fileHash(root, source)
	if err != nil {
		return err
	}
	existing, err := fileHash(root, target)
	if err != nil {
		return err
	}
	if !bytes.Equal(generated, existing) {
		return fmt.Errorf("installation generated a library that conflicts with existing %s", target)
	}
	return nil
}

func fileHash(root *os.Root, path string) ([]byte, error) {
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	hash := sha256.New()
	count, err := io.Copy(hash, io.LimitReader(file, maxArtifactSize+1))
	if err != nil {
		return nil, err
	}
	if count > maxArtifactSize {
		return nil, fmt.Errorf("%s exceeds the expected size", path)
	}
	return hash.Sum(nil), nil
}
