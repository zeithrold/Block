package launcher

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type ResourcePackDetails struct {
	Selected      string
	Compatibility string
	Description   string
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
	selected := selectedResourcePacks(root.FS(), filepath.ToSlash(filepath.Join(gameDir, "options.txt")), format)
	for i, entry := range entries {
		selection := "Unknown"
		switch {
		case selected[entry.Name]:
			selection = "Yes"
		case selected != nil:
			selection = "No"
		}
		var metadata resourcePackMetadata
		var metadataOK bool
		path := filepath.Join(directory, entry.Name)
		if entry.Directory {
			metadataOK = readPackJSON(root.FS(), filepath.ToSlash(filepath.Join(path, "pack.mcmeta")), &metadata)
		} else {
			metadataOK = readArchiveJSON(root, path, "pack.mcmeta", &metadata)
		}
		if !metadataOK {
			metadata = resourcePackMetadata{}
		}
		entries[i].ResourcePack = ResourcePackDetails{
			Selected: selection, Compatibility: metadata.compatibility(format),
			Description: packDescription(metadata.Pack.Description),
		}
	}
}

func selectedResourcePacks(source fs.FS, path string, format packFormat) map[string]bool {
	info, err := fs.Stat(source, path)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	file, err := source.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = file.Close() }()
	var value string
	scanner := bufio.NewScanner(io.LimitReader(file, 1<<20))
	for scanner.Scan() {
		if data, ok := strings.CutPrefix(scanner.Text(), "resourcePacks:"); ok {
			value = data
		}
	}
	var packs []string
	if scanner.Err() != nil || json.Unmarshal([]byte(value), &packs) != nil || packs == nil {
		return nil
	}
	selected := make(map[string]bool, len(packs))
	for _, pack := range packs {
		if name, ok := strings.CutPrefix(pack, "file/"); ok {
			selected[name] = true
			continue
		}
		// Older versions saved bare filenames. Built-in packs can also have bare IDs.
		if format.major < 5 && pack != "vanilla" && pack != "programmer_art" && pack != "high_contrast" {
			selected[pack] = true
		}
	}
	return selected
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
