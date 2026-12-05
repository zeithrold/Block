package launcher

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
)

func (w Workspace) withGameDirectoryLock(ctx context.Context, id string, create bool, run func(*os.Root, string, bool, Manifest) error) error {
	settings, err := w.readSettings()
	if err != nil {
		return err
	}
	mode := settings.Launch.DataMode
	if mode == "isolated" && id == "" {
		return errors.New("specify --game <name> in isolated mode. Use block-cli versions list to find local game names")
	}
	if create && id == "" {
		if err := os.MkdirAll(w.root, 0o700); err != nil {
			return err
		}
	}
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	var manifest Manifest
	if id != "" {
		manifest, err = readManifest(root, id)
		if err != nil {
			return fmt.Errorf("find game %q: %w", id, err)
		}
	}
	gameDir := gameDirectory(id, mode)
	lock := flock.New(filepath.Join(w.root, gameDir, ".block-launch.lock"))
	defer func() { _ = lock.Close() }()
	locked, err := lock.TryLock()
	if err != nil {
		return err
	}
	if !locked {
		return errors.New("the game directory is in use by another Block command or launch")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return run(root, gameDir, mode == "shared", manifest)
}

type gameOptionFile struct {
	data []byte
	mode fs.FileMode
}

func readGameOptionFile(root *os.Root, name string) (gameOptionFile, error) {
	const limit = 4 << 20
	info, err := root.Stat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return gameOptionFile{mode: 0o600}, nil
	}
	if err != nil {
		return gameOptionFile{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return gameOptionFile{}, fmt.Errorf("%s must be a regular settings file no larger than %d bytes", name, limit)
	}
	file, err := root.Open(name)
	if err != nil {
		return gameOptionFile{}, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return gameOptionFile{}, err
	}
	if len(data) > limit {
		return gameOptionFile{}, fmt.Errorf("settings file %s is too large", name)
	}
	return gameOptionFile{data, info.Mode().Perm()}, nil
}

func (f gameOptionFile) write(root *os.Root, name string, data []byte) error {
	if bytes.Equal(f.data, data) {
		return nil
	}
	if err := checkGameOptionDestination(root, name); err != nil {
		return err
	}
	if err := root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		return err
	}
	temp := filepath.Join(filepath.Dir(name), ".block-options-"+rand.Text())
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, f.mode)
	if err != nil {
		return err
	}
	defer func() { _ = root.Remove(temp) }()
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return err
	}
	return root.Rename(temp, name)
}

func checkGameOptionDestination(root *os.Root, name string) error {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("cannot replace %s because it is not a regular settings file", name)
	}
	return nil
}
