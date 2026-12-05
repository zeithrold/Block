package launcher

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type ResourcePackDetails struct {
	Selected      string
	Compatibility string
	Description   string
	Priority      int
}

type resourcePackMetadata struct {
	Pack struct {
		Description any             `json:"description"`
		Format      int             `json:"pack_format"`
		Supported   json.RawMessage `json:"supported_formats"`
		Min         json.RawMessage `json:"min_format"`
		Max         json.RawMessage `json:"max_format"`
	} `json:"pack"`
}

func readResourcePacks(root *os.Root, gameDir, directory string, format packFormat, entries []ContentEntry) {
	var priorities map[string]int
	if file, err := readGameOptionFile(root, filepath.Join(gameDir, "options.txt")); err == nil {
		if active, err := resourcePackOrder(minecraftOptions(file.data), entries, format); err == nil && active != nil {
			priorities = make(map[string]int)
			for i, name := range active {
				priorities[name] = i + 1
			}
		}
	}
	for i, entry := range entries {
		selection := "Unknown"
		switch {
		case priorities[entry.Name] != 0:
			selection = "Yes"
		case priorities != nil:
			selection = "No"
		}
		metadata := readResourcePackMetadata(root, directory, entry)
		entries[i].ResourcePack = ResourcePackDetails{
			Selected: selection, Compatibility: metadata.compatibility(format),
			Description: packDescription(metadata.Pack.Description), Priority: priorities[entry.Name],
		}
	}
	slices.SortStableFunc(entries, func(a, b ContentEntry) int {
		first, second := a.ResourcePack.Priority, b.ResourcePack.Priority
		if first == 0 {
			first = len(entries) + 1
		}
		if second == 0 {
			second = len(entries) + 1
		}
		return first - second
	})
}

func readResourcePackMetadata(root *os.Root, directory string, entry ContentEntry) resourcePackMetadata {
	var metadata resourcePackMetadata
	var ok bool
	path := filepath.Join(directory, entry.Name)
	if entry.Directory {
		ok = readPackJSON(root.FS(), filepath.ToSlash(filepath.Join(path, "pack.mcmeta")), &metadata)
	} else {
		ok = readArchiveJSON(root, path, "pack.mcmeta", &metadata)
	}
	if !ok {
		return resourcePackMetadata{}
	}
	return metadata
}

func readArchiveJSON(root *os.Root, path, entry string, target any) bool {
	file, archive := openPackArchive(root, path)
	if file == nil {
		return false
	}
	defer func() { _ = file.Close() }()
	return readPackJSON(archive, entry, target)
}

func openPackArchive(root *os.Root, path string) (*os.File, *zip.Reader) {
	info, err := root.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, nil
	}
	file, err := root.Open(path)
	if err != nil {
		return nil, nil
	}
	archive, err := zip.NewReader(file, info.Size())
	if err != nil {
		_ = file.Close()
		return nil, nil
	}
	return file, archive
}

func readPackJSON(source fs.FS, path string, target any) bool {
	return json.Unmarshal(readPackData(source, path), target) == nil
}

func readPackData(source fs.FS, path string) []byte {
	const limit = 256 << 10
	info, err := fs.Stat(source, path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil
	}
	file, err := source.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(data) > limit {
		return nil
	}
	return data
}

var legacyTextCode = regexp.MustCompile(`(?i)§[0-9a-fk-orx]`)

func packDescription(component any) string {
	var text strings.Builder
	appendPackText(&text, component)
	return strings.Join(strings.Fields(legacyTextCode.ReplaceAllString(text.String(), "")), " ")
}

func appendPackText(text *strings.Builder, component any) {
	switch value := component.(type) {
	case string:
		text.WriteString(value)
	case []any:
		for _, part := range value {
			appendPackText(text, part)
		}
	case map[string]any:
		for _, key := range []string{"text", "fallback", "translate"} {
			if literal, ok := value[key].(string); ok {
				text.WriteString(literal)
				break
			}
		}
		appendPackText(text, value["extra"])
	}
}
