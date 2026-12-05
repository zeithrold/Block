package modpack

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/zeithrold/block/internal/launcher"
)

const (
	maxFile       = 1 << 30
	maxArchive    = 12 << 30
	maxEntries    = 30000
	maxDescriptor = 8 << 20
)

type Pack struct {
	launcher.Modpack
	Minecraft string
	ModLoader string
	Optional  int

	zip       *zip.ReadCloser
	files     []file
	cf        []reference
	overrides []override
}

type override struct {
	path  string
	entry *zip.File
	layer int
}

type file struct {
	path, name, page, reason string
	urls                     []string
	size                     int64
	hashes                   checksums
}

type checksums struct {
	sha512, sha1, md5 string
}

func Open(filename string) (*Pack, error) {
	reader, err := zip.OpenReader(filename)
	if err != nil {
		return nil, fmt.Errorf("open modpack archive: %w", err)
	}
	p := Pack{zip: reader}
	if err := p.read(); err != nil {
		_ = reader.Close()
		return nil, err
	}
	return &p, nil
}

func (p *Pack) Close() error { return p.zip.Close() }

func (p *Pack) read() error {
	if len(p.zip.File) > maxEntries {
		return errors.New("modpack archive has too many entries")
	}
	index := make(map[string]*zip.File, len(p.zip.File))
	var size uint64
	for _, entry := range p.zip.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if !safePath(name) || (!entry.Mode().IsRegular() && !entry.Mode().IsDir()) {
			return fmt.Errorf("unsafe modpack archive entry %q", entry.Name)
		}
		key := strings.ToLower(name)
		if index[key] != nil {
			return fmt.Errorf("duplicate modpack archive entry %q", entry.Name)
		}
		if entry.UncompressedSize64 > maxFile {
			return fmt.Errorf("modpack archive entry %q is too large", entry.Name)
		}
		size += entry.UncompressedSize64
		if size > maxArchive {
			return errors.New("expanded modpack archive is too large")
		}
		index[key] = entry
	}
	cf, mr := index["manifest.json"], index["modrinth.index.json"]
	switch {
	case cf != nil && mr != nil:
		return errors.New("modpack archive contains both CurseForge and Modrinth manifests")
	case cf != nil && cf.Name == "manifest.json":
		return p.readCurseForge(cf)
	case mr != nil && mr.Name == "modrinth.index.json":
		return p.readModrinth(mr)
	default:
		return errors.New("modpack archive requires manifest.json or modrinth.index.json at its root")
	}
}

func (p *Pack) addOverrides(prefix string, layer int) error {
	if !safePath(prefix) {
		return fmt.Errorf("invalid overrides directory %q", prefix)
	}
	for _, entry := range p.zip.File {
		if entry.Name == prefix && !entry.Mode().IsDir() {
			return fmt.Errorf("overrides path %q must be a directory", prefix)
		}
		name, found := strings.CutPrefix(entry.Name, prefix+"/")
		if !found || entry.Mode().IsDir() {
			continue
		}
		p.overrides = append(p.overrides, override{path: name, entry: entry, layer: layer})
	}
	return nil
}

func descriptor(entry *zip.File, target any) error {
	if !entry.Mode().IsRegular() || entry.UncompressedSize64 > maxDescriptor {
		return fmt.Errorf("invalid modpack descriptor %q", entry.Name)
	}
	reader, err := entry.Open()
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	data, err := io.ReadAll(io.LimitReader(reader, maxDescriptor+1))
	if err != nil || len(data) > maxDescriptor || !json.Valid(data) {
		return fmt.Errorf("invalid JSON in %s", entry.Name)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("read %s: %w", entry.Name, err)
	}
	return nil
}

func safePath(value string) bool {
	if len(value) > 1024 || value == "." || !fs.ValidPath(value) {
		return false
	}
	for part := range strings.SplitSeq(value, "/") {
		if !launcher.ValidVersionID(part) {
			return false
		}
		stem, _, _ := strings.Cut(strings.ToUpper(part), ".")
		switch stem {
		case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
			return false
		}
		if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9' {
			return false
		}
	}
	return true
}

type Plan struct {
	pack  *Pack
	files []file
}

func (p *Pack) FileCounts() (required, optional, overrides int) {
	return len(p.files) + len(p.cf), p.Optional, len(p.overrides)
}

func (p *Pack) Resolve(ctx context.Context, gameName string, client curseForgeMetadata) (Plan, error) {
	if !safePath(gameName) || strings.Contains(gameName, "/") {
		return Plan{}, fmt.Errorf("invalid local modpack name %q", gameName)
	}
	// Check the archive paths before contacting either service.
	if err := p.validatePaths(gameName, p.files); err != nil {
		return Plan{}, err
	}
	files := p.files
	if len(p.cf) != 0 {
		var err error
		files, err = p.resolveCurseForge(ctx, client)
		if err != nil {
			return Plan{}, err
		}
		if err := p.validatePaths(gameName, files); err != nil {
			return Plan{}, err
		}
	}
	return Plan{pack: p, files: files}, nil
}

func (p *Pack) validatePaths(gameName string, files []file) error {
	type target struct {
		name  string
		layer int
	}
	targets := make(map[string]target, len(files)+len(p.overrides))
	add := func(name string, layer int) error {
		if !safePath(name) {
			return fmt.Errorf("invalid modpack destination %q", name)
		}
		key := strings.ToLower(name)
		top, _, _ := strings.Cut(key, "/")
		switch top {
		case strings.ToLower(gameName + ".json"), strings.ToLower(gameName + ".jar"), ".block-launch.lock":
			return fmt.Errorf("modpack file %q conflicts with a launcher file", name)
		}
		if prev, ok := targets[key]; ok && (prev.name != name || prev.layer >= layer) {
			return fmt.Errorf("conflicting modpack destinations %q and %q", prev.name, name)
		}
		targets[key] = target{name: name, layer: layer}
		return nil
	}
	for _, file := range files {
		if file.path != "" {
			if err := add(file.path, 0); err != nil {
				return err
			}
		}
	}
	for _, file := range p.overrides {
		if err := add(file.path, file.layer); err != nil {
			return err
		}
	}
	for key, entry := range targets {
		for parent := path.Dir(key); parent != "."; parent = path.Dir(parent) {
			if _, exists := targets[parent]; exists {
				return fmt.Errorf("modpack directory %q conflicts with file %q", parent, entry.name)
			}
		}
	}
	return nil
}
