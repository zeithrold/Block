package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type version struct {
	id          string
	manifest    manifest
	clientJarID string
}

func (v version) javaMajor() int {
	if v.manifest.JavaVersion.Major != 0 {
		return v.manifest.JavaVersion.Major
	}
	if v.manifest.LegacyArgs != "" {
		return 8
	}
	return 0
}

type Candidate struct {
	ID      string
	Type    string
	Problem error
}

type download struct {
	Path string `json:"path"`
}

type manifest struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	InheritsFrom string `json:"inheritsFrom"`
	Jar          string `json:"jar"`
	MainClass    string `json:"mainClass"`
	JavaVersion  struct {
		Major int `json:"majorVersion"`
	} `json:"javaVersion"`
	Arguments  arguments `json:"arguments"`
	LegacyArgs string    `json:"minecraftArguments"`
	Downloads  struct {
		Client *download `json:"client"`
	} `json:"downloads"`
	Assets     string `json:"assets"`
	AssetIndex struct {
		ID string `json:"id"`
	} `json:"assetIndex"`
	Logging struct {
		Client struct {
			Argument string `json:"argument"`
			File     struct {
				ID string `json:"id"`
			} `json:"file"`
		} `json:"client"`
	} `json:"logging"`
	Libraries []library `json:"libraries"`
}

func validID(id string) bool {
	return filepath.IsLocal(id) && !strings.ContainsAny(id, `/\:*?"<>|`) &&
		strings.IndexFunc(id, unicode.IsControl) < 0 && !strings.HasSuffix(id, ".") && !strings.HasSuffix(id, " ")
}

func (w Workspace) Discover() ([]Candidate, error) {
	root, err := os.OpenRoot(w.root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", w.root, err)
	}
	defer func() { _ = root.Close() }()
	dirs, err := fs.ReadDir(root.FS(), "versions")
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read versions: %w", err)
	}
	var candidates []Candidate
	for _, dir := range dirs {
		id := dir.Name()
		if !dir.IsDir() || !validID(id) {
			continue
		}
		m, err := readManifest(root, id)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		candidates = append(candidates, Candidate{ID: id, Type: m.Type, Problem: err})
	}
	return candidates, nil
}

func (w Workspace) resolveVersion(id string) (version, error) {
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return version{}, fmt.Errorf("open %s: %w", w.root, err)
	}
	defer func() { _ = root.Close() }()
	var chain []manifest
	seen := make(map[string]bool)
	for next := id; next != ""; {
		if seen[next] {
			return version{}, fmt.Errorf("version %q has a circular inheritsFrom reference to %q", id, next)
		}
		seen[next] = true
		m, err := readManifest(root, next)
		if err != nil {
			return version{}, fmt.Errorf("resolve version %q: %w", id, err)
		}
		chain = append(chain, m)
		next = m.InheritsFrom
	}
	if len(chain) == 0 {
		return version{}, errors.New("provide a Minecraft version ID")
	}

	v := version{id: id, clientJarID: chain[len(chain)-1].ID}
	for i := len(chain) - 1; i >= 0; i-- {
		m := chain[i]
		switch {
		case m.Jar != "":
			v.clientJarID = m.Jar
		case m.Downloads.Client != nil:
			v.clientJarID = m.ID
		default:
			if _, err := root.Stat(versionFile(m.ID, ".jar")); err == nil {
				v.clientJarID = m.ID
			}
		}
		mergeManifest(&v.manifest, m)
	}
	if v.manifest.MainClass == "" {
		return version{}, fmt.Errorf("version %q has no mainClass", id)
	}
	return v, nil
}

func versionFile(id, extension string) string {
	return filepath.Join("versions", id, id+extension)
}

func readManifest(root *os.Root, id string) (manifest, error) {
	if !validID(id) {
		return manifest{}, fmt.Errorf("invalid version ID %q", id)
	}
	var m manifest
	path := versionFile(id, ".json")
	if err := readJSON(root, path, &m); err != nil {
		return manifest{}, err
	}
	if m.ID != id {
		return manifest{}, fmt.Errorf("%s: expected version ID %q, got %q", path, id, m.ID)
	}
	if (m.Jar != "" && !validID(m.Jar)) || m.JavaVersion.Major < 0 {
		return manifest{}, fmt.Errorf("%s: invalid jar or javaVersion", path)
	}
	return m, nil
}

func readJSON(root *os.Root, path string, target any) error {
	file, err := root.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()
	const maxJSON = 64 << 20
	limited := &io.LimitedReader{R: file, N: maxJSON + 1}
	decoder := json.NewDecoder(limited)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) || limited.N <= 0 {
		return fmt.Errorf("invalid or oversized JSON in %s", path)
	}
	return nil
}

func mergeManifest(dst *manifest, m manifest) {
	if m.Type != "" {
		dst.Type = m.Type
	}
	if m.MainClass != "" {
		dst.MainClass = m.MainClass
	}
	if m.JavaVersion.Major != 0 {
		dst.JavaVersion = m.JavaVersion
	}
	if m.Assets != "" {
		dst.Assets = m.Assets
	}
	if m.AssetIndex.ID != "" {
		dst.AssetIndex = m.AssetIndex
	} else if m.Assets != "" {
		dst.AssetIndex.ID = m.Assets
	}
	if m.Logging.Client.File.ID != "" {
		dst.Logging = m.Logging
	}
	if m.LegacyArgs != "" {
		dst.LegacyArgs = m.LegacyArgs
		dst.Arguments.Game = nil
	}
	dst.Arguments.JVM = append(dst.Arguments.JVM, m.Arguments.JVM...)
	dst.Arguments.Game = append(dst.Arguments.Game, m.Arguments.Game...)
	dst.Libraries = append(slices.Clone(m.Libraries), dst.Libraries...)
}
