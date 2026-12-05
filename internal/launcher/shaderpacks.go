package launcher

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/magiconair/properties"
)

type ShaderPackDetails struct {
	Selected     string
	Requirements string
	Description  string
}

type shaderSelection struct {
	name   string
	known  bool
	toggle string
}

func (s shaderSelection) selected(name string) string {
	switch {
	case !s.known:
		return "Unknown"
	case name != s.name:
		return "No"
	default:
		return "Yes"
	}
}

func readShaderPacks(root *os.Root, directory string, selection shaderSelection, entries []ContentEntry) {
	for i, entry := range entries {
		pack := shaderPackDetails(root, filepath.Join(directory, entry.Name), entry.Directory)
		pack.Selected = selection.selected(entry.Name)
		entries[i].ShaderPack = pack
	}
}

func hasOptiFine(game Manifest) bool {
	if pack := game.Block; pack != nil && (pack.OptiFine != "" || pack.OptiFineMod != "") {
		return true
	}
	return slices.ContainsFunc(game.Libraries, func(library Library) bool {
		return strings.HasPrefix(strings.ToLower(library.Name), "optifine:optifine:")
	})
}

func selectedShaderPack(source fs.FS, gameDir, renderer string) shaderSelection {
	if renderer != "" {
		return rendererShaderSelection(source, gameDir, renderer)
	}
	var chosen shaderSelection
	var conflictingPack, conflictingToggle bool
	for _, name := range []string{"optifine", "iris", "oculus"} {
		selection := rendererShaderSelection(source, gameDir, name)
		if selection.known {
			if chosen.known && selection.name != chosen.name {
				conflictingPack = true
			}
			chosen.name, chosen.known = selection.name, true
		}
		if selection.toggle != "" {
			if chosen.toggle != "" && selection.toggle != chosen.toggle {
				conflictingToggle = true
			}
			chosen.toggle = selection.toggle
		}
	}
	if conflictingPack {
		chosen.known = false
	}
	if conflictingToggle {
		chosen.toggle = ""
	}
	return chosen
}

func rendererShaderSelection(source fs.FS, gameDir, renderer string) shaderSelection {
	config := path.Join(gameDir, shaderSettingsPaths[renderer])
	selection := readShaderSelection(source, config, renderer != "optifine")
	if renderer == "optifine" && selection.toggle != "On" {
		_, err := fs.Stat(source, config)
		if selection.toggle != "Off" && !errors.Is(err, fs.ErrNotExist) {
			return selection
		}
		if saved := readOptiFineSelection(source, gameDir); saved != "" {
			return shaderSelection{name: saved, known: true, toggle: "Off"}
		}
	}
	return selection
}

func readShaderSelection(source fs.FS, config string, hasToggle bool) shaderSelection {
	props := readShaderProperties(source, config, false)
	if props == nil {
		return shaderSelection{}
	}
	name, known := props.Get("shaderPack")
	toggle, toggleKnown := props.Get("enableShaders")
	if !known && (!hasToggle || !toggleKnown) {
		return shaderSelection{}
	}
	state := "On"
	if hasToggle {
		if toggle == "false" {
			state = "Off"
		}
	} else if name == "" || name == "OFF" || name == "(off)" {
		state = "Off"
	}
	if name == "(internal)" || (!hasToggle && (name == "OFF" || name == "(off)")) {
		name = ""
	}
	return shaderSelection{name: name, known: true, toggle: state}
}

func shaderPackDetails(root *os.Root, location string, directory bool) ShaderPackDetails {
	if directory {
		source, err := fs.Sub(root.FS(), filepath.ToSlash(location))
		if err != nil {
			return ShaderPackDetails{}
		}
		return shaderMetadata(source)
	}
	file, archive := openPackArchive(root, location)
	if file == nil {
		return ShaderPackDetails{}
	}
	defer func() { _ = file.Close() }()
	return shaderMetadata(archive)
}

func shaderMetadata(source fs.FS) ShaderPackDetails {
	shaders := shaderDirectory(source)
	if shaders == "" {
		return ShaderPackDetails{}
	}
	props := readShaderProperties(source, path.Join(shaders, "shaders.properties"), true)
	var metadata resourcePackMetadata
	var description string
	if readPackJSON(source, path.Join(path.Dir(shaders), "pack.mcmeta"), &metadata) {
		description = packDescription(metadata.Pack.Description)
	}
	return ShaderPackDetails{Requirements: shaderRequirements(props), Description: description}
}

func shaderDirectory(source fs.FS) string {
	if info, err := fs.Stat(source, "shaders"); err == nil && info.IsDir() {
		return "shaders"
	}
	var found string
	_ = fs.WalkDir(source, ".", func(location string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() && entry.Name() == "shaders" {
			found = location
			return fs.SkipAll
		}
		return err
	})
	return found
}

func readShaderProperties(source fs.FS, file string, allowUTF8 bool) *properties.Properties {
	data := readPackData(source, file)
	if data == nil {
		return nil
	}
	loader := properties.Loader{Encoding: properties.ISO_8859_1, DisableExpansion: true}
	if allowUTF8 && utf8.Valid(data) {
		loader.Encoding = properties.UTF8
	} else {
		return decodeShaderSettings(data)
	}
	props, err := loader.LoadBytes(data)
	if err != nil {
		return nil
	}
	return props
}

func shaderRequirements(props *properties.Properties) string {
	if props == nil {
		return ""
	}
	var requirements []string
	features := strings.Fields(props.GetString("iris.features.required", ""))
	if len(features) > 0 {
		requirements = append(requirements, "Iris: "+strings.Join(features, ", "))
	}
	for _, key := range props.Keys() {
		if game, ok := strings.CutPrefix(key, "version."); ok && game != "" {
			if build := strings.TrimSpace(props.GetString(key, "")); build != "" {
				requirements = append(requirements, "OptiFine "+build+"+ (Minecraft "+game+")")
			}
		}
	}
	return strings.Join(requirements, " · ")
}
