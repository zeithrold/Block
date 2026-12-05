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

	"github.com/gofrs/flock"
)

type ModChange struct {
	Path    string
	Shared  bool
	Changed bool
}

func FindModFiles(entries []ContentEntry, query string) ([]ContentEntry, error) {
	var byFile, byID []ContentEntry
	for _, entry := range entries {
		if entry.Name == query {
			byFile = append(byFile, entry)
		}
		if entry.Mod.ID == query {
			byID = append(byID, entry)
		}
	}
	if len(byFile) > 0 {
		return byFile, nil
	}
	if len(byID) > 1 {
		files := make([]string, 0, len(byID))
		for _, entry := range byID {
			files = append(files, fmt.Sprintf("%q", entry.Name))
		}
		return nil, fmt.Errorf("multiple JARs contain mod %q. Use a filename: %s", query, strings.Join(files, ", "))
	}
	if len(byID) == 0 {
		return nil, fmt.Errorf("no mod found for %q", query)
	}
	return byID, nil
}

func (w Workspace) SetModEnabled(ctx context.Context, id, selector string, enabled bool) (ModChange, error) {
	return w.changeMods(ctx, id, false, func(root *os.Root, gameDir, directory string, created *CreatedGame) (string, bool, error) {
		files, err := readContentEntries(root, directory, Mods)
		if err != nil {
			return "", false, err
		}
		entries := readMods(root, gameDir, directory, created, modTarget{}, files)
		matched, err := FindModFiles(entries, selector)
		if err != nil {
			return "", false, err
		}
		entry := matched[0]
		if enabled != entry.Disabled {
			return entry.Name, false, nil
		}
		destination := entry.Name + ".disabled"
		if enabled {
			destination = entry.Name[:len(entry.Name)-len(".disabled")]
		}
		oldName, newName := filepath.Join(directory, entry.Name), filepath.Join(directory, destination)
		if err := linkModFile(root, oldName, newName); err != nil {
			return "", false, err
		}
		if err := root.Remove(oldName); err != nil {
			return "", false, errors.Join(err, root.Remove(newName))
		}
		return destination, true, nil
	})
}

func (w Workspace) InstallMod(ctx context.Context, id, source string) (ModChange, error) {
	name := filepath.Base(source)
	if !strings.EqualFold(filepath.Ext(name), ".jar") || strings.HasPrefix(name, ".") || !ValidVersionID(name) {
		return ModChange{}, errors.New("provide a local .jar file with a valid mod filename")
	}
	info, err := os.Stat(source)
	if err != nil {
		return ModChange{}, err
	}
	if !info.Mode().IsRegular() {
		return ModChange{}, errors.New("mod JAR must be a regular file")
	}
	file, err := os.Open(source) // #nosec G304 G703 -- The source is the user's explicit local installation input.
	if err != nil {
		return ModChange{}, err
	}
	defer func() { _ = file.Close() }()
	info, err = file.Stat()
	if err != nil {
		return ModChange{}, err
	}
	if _, err := zip.NewReader(file, info.Size()); err != nil {
		return ModChange{}, fmt.Errorf("invalid mod JAR: %w", err)
	}
	return w.changeMods(ctx, id, true, func(root *os.Root, _, directory string, _ *CreatedGame) (string, bool, error) {
		destination := filepath.Join(directory, name)
		for _, path := range []string{destination, destination + ".disabled"} {
			if err := vacantModPath(root, path); err != nil {
				return "", false, err
			}
		}
		staged := filepath.Join(directory, ".block-install-"+rand.Text())
		out, err := root.OpenFile(staged, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return "", false, err
		}
		defer func() { _ = root.Remove(staged) }()
		size, err := io.Copy(out, modInstallReader{ctx, file})
		if err == nil {
			if _, zipErr := zip.NewReader(out, size); zipErr != nil {
				err = fmt.Errorf("invalid mod JAR: %w", zipErr)
			}
		}
		if err := errors.Join(err, out.Close(), ctx.Err()); err != nil {
			return "", false, err
		}
		if err := linkModFile(root, staged, destination); err != nil {
			return "", false, err
		}
		return name, true, nil
	})
}

func (w Workspace) changeMods(ctx context.Context, id string, install bool, change func(*os.Root, string, string, *CreatedGame) (string, bool, error)) (ModChange, error) {
	settings, err := w.readSettings()
	if err != nil {
		return ModChange{}, err
	}
	mode := settings.Launch.DataMode
	if mode == "isolated" && id == "" {
		return ModChange{}, errors.New("specify --game <name> in isolated mode. Use block-cli versions list to find local game names")
	}
	if install && id == "" {
		if err := os.MkdirAll(w.root, 0o700); err != nil {
			return ModChange{}, err
		}
	}
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return ModChange{}, err
	}
	defer func() { _ = root.Close() }()
	var created *CreatedGame
	if id != "" {
		manifest, err := readManifest(root, id)
		if err != nil {
			return ModChange{}, fmt.Errorf("find game %q: %w", id, err)
		}
		created = manifest.Block
	}
	gameDir := gameDirectory(id, mode)
	lock := flock.New(filepath.Join(w.root, gameDir, ".block-launch.lock"))
	defer func() { _ = lock.Close() }()
	locked, err := lock.TryLock()
	if err != nil {
		return ModChange{}, err
	}
	if !locked {
		return ModChange{}, errors.New("the game directory is in use by another Block command or launch")
	}
	if err := ctx.Err(); err != nil {
		return ModChange{}, err
	}
	directory := filepath.Join(gameDir, string(Mods))
	if install {
		if err := root.MkdirAll(directory, 0o700); err != nil {
			return ModChange{}, err
		}
	}
	name, changed, err := change(root, gameDir, directory, created)
	if err != nil {
		return ModChange{}, err
	}
	return ModChange{Path: filepath.Join(w.root, directory, name), Shared: mode == "shared", Changed: changed}, nil
}

func vacantModPath(root *os.Root, path string) error {
	if _, err := root.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		if err != nil {
			return err
		}
		return fmt.Errorf("mod file %q already exists", filepath.Base(path))
	}
	return nil
}

func linkModFile(root *os.Root, source, target string) error {
	if err := root.Link(source, target); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("mod file %q already exists", filepath.Base(target))
		}
		return fmt.Errorf("publish mod file %q: %w", filepath.Base(target), err)
	}
	return nil
}

type modInstallReader struct {
	ctx  context.Context
	file *os.File
}

func (r modInstallReader) Read(data []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.file.Read(data)
}
