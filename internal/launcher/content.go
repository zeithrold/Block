package launcher

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type ContentKind string

const (
	Mods          ContentKind = "mods"
	ResourcePacks ContentKind = "resourcepacks"
	ShaderPacks   ContentKind = "shaderpacks"
)

type ContentEntry struct {
	Name         string
	Directory    bool
	Disabled     bool
	ResourcePack ResourcePackDetails
	ShaderPack   ShaderPackDetails
	Mod          ModDetails
}

type ContentList struct {
	Entries      []ContentEntry
	GameDir      string
	Shared       bool
	ShaderSwitch string
	ModLoader    string
}

// ListContent inventories the shared game directory or an isolated game's directory.
func (w Workspace) ListContent(id string, kind ContentKind) (ContentList, error) {
	if kind != Mods && kind != ResourcePacks && kind != ShaderPacks {
		return ContentList{}, fmt.Errorf("unknown game content kind %q", kind)
	}
	settings, err := w.readSettings()
	if err != nil {
		return ContentList{}, err
	}
	if settings.Launch.DataMode == "isolated" && id == "" {
		return ContentList{}, errors.New("specify --game <name> in isolated mode. Use block-cli versions list to find local game names")
	}
	root, err := os.OpenRoot(w.root)
	if id == "" && errors.Is(err, fs.ErrNotExist) {
		return ContentList{}, nil
	}
	if err != nil {
		return ContentList{}, fmt.Errorf("open %s: %w", w.root, err)
	}
	defer func() { _ = root.Close() }()
	if id != "" {
		if _, err := readManifest(root, id); err != nil {
			return ContentList{}, fmt.Errorf("find game %q: %w", id, err)
		}
	}
	gameDir := gameDirectory(id, settings.Launch.DataMode)
	directory := filepath.Join(gameDir, string(kind))
	content, err := readContentEntries(root, directory, kind)
	if err != nil {
		return ContentList{}, err
	}
	list := ContentList{Entries: content, GameDir: filepath.Join(w.root, gameDir), Shared: settings.Launch.DataMode == "shared"}
	if len(content) == 0 && kind != ShaderPacks {
		return list, nil
	}
	var game version
	if id != "" {
		game, _ = resolveVersion(root, id)
	}
	switch kind {
	case Mods:
		target := identifyModTarget(root, game)
		list.ModLoader = target.label()
		list.Entries = readMods(root, gameDir, directory, game.manifest.Block, target, content)
	case ResourcePacks:
		var format packFormat
		if game.clientJarID != "" {
			format = clientPackFormat(root, versionFile(game.clientJarID, ".jar"))
		}
		readResourcePacks(root, gameDir, directory, format, content)
	case ShaderPacks:
		renderer, _ := shaderRenderer(root, gameDir, game.manifest, "")
		selection := selectedShaderPack(root.FS(), filepath.ToSlash(gameDir), renderer)
		list.ShaderSwitch = selection.toggle
		readShaderPacks(root, directory, selection, content)
	}
	return list, nil
}

func readContentEntries(root *os.Root, directory string, kind ContentKind) ([]ContentEntry, error) {
	entries, err := fs.ReadDir(root.FS(), filepath.ToSlash(directory))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", filepath.Join(root.Name(), directory), err)
	}

	var content []ContentEntry
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join(directory, name)
		mode := entry.Type()
		if mode&fs.ModeSymlink != 0 {
			info, err := root.Stat(path)
			if err != nil {
				continue
			}
			mode = info.Mode()
		}
		lower := strings.ToLower(name)
		switch {
		case mode.IsRegular() && kind == Mods:
			disabled := strings.HasSuffix(lower, ".jar.disabled")
			if disabled || strings.HasSuffix(lower, ".jar") {
				content = append(content, ContentEntry{Name: name, Disabled: disabled})
			}
		case mode.IsRegular() && strings.HasSuffix(lower, ".zip"):
			content = append(content, ContentEntry{Name: name})
		case mode.IsDir() && isUnpackedPack(root, path, kind):
			content = append(content, ContentEntry{Name: name, Directory: true})
		}
	}
	return content, nil
}

func isUnpackedPack(root *os.Root, path string, kind ContentKind) bool {
	switch kind {
	case ResourcePacks:
		info, err := root.Stat(filepath.Join(path, "pack.mcmeta"))
		return err == nil && info.Mode().IsRegular()
	case ShaderPacks:
		info, err := root.Stat(filepath.Join(path, "shaders"))
		return err == nil && info.IsDir()
	default:
		return false
	}
}
