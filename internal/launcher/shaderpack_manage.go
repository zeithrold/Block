package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const optiFineSelectionFile = ".block-optifine-shader.json"

var shaderSettingsPaths = map[string]string{
	"iris":     "config/iris.properties",
	"oculus":   "config/oculus.properties",
	"optifine": "optionsshaders.txt",
}

type ShaderPackChange struct {
	Action, Pack, Renderer string
}

func (w Workspace) ChangeShaderPack(ctx context.Context, id string, change ShaderPackChange) (PackChange, error) {
	var result PackChange
	err := w.withGameDirectoryLock(ctx, id, false, func(root *os.Root, gameDir string, shared bool, manifest Manifest) error {
		if id != "" {
			if game, err := resolveVersion(root, id); err == nil {
				manifest = game.manifest
			}
		}
		renderer, err := shaderRenderer(root, gameDir, manifest, change.Renderer)
		if err != nil {
			return err
		}
		name := filepath.Join(gameDir, filepath.FromSlash(shaderSettingsPaths[renderer]))
		file, err := readGameOptionFile(root, name)
		if err != nil {
			return err
		}
		shaderName, state, err := change.apply(root, gameDir, name, renderer, file)
		if err == nil {
			result = PackChange{shaderName, filepath.Join(w.root, gameDir), shared, state}
		}
		return err
	})
	return result, err
}

func shaderRenderer(root *os.Root, gameDir string, manifest Manifest, explicit string) (string, error) {
	if explicit != "" {
		if _, ok := shaderSettingsPaths[explicit]; !ok {
			return "", errors.New("specify iris, oculus, or optifine for --renderer")
		}
		return explicit, nil
	}
	var renderers []string
	if hasOptiFine(manifest) {
		renderers = append(renderers, "optifine")
	}
	directory := filepath.Join(gameDir, string(Mods))
	mods, err := readContentEntries(root, directory, Mods)
	if err != nil {
		return "", err
	}
	target := identifyModTarget(root, version{manifest: manifest})
	for _, entry := range mods {
		if entry.Disabled {
			continue
		}
		for _, candidate := range inspectModFile(root, directory, entry, manifest.Block).variants {
			if _, ok := shaderSettingsPaths[candidate.ID]; ok && !slices.Contains(renderers, candidate.ID) && !candidate.serverOnly &&
				(target.loader == "" || candidate.supportsLoader(target, false)) {
				renderers = append(renderers, candidate.ID)
			}
		}
	}
	if len(renderers) == 0 {
		for renderer, name := range shaderSettingsPaths {
			_, err := root.Lstat(filepath.Join(gameDir, filepath.FromSlash(name)))
			if err == nil {
				renderers = append(renderers, renderer)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return "", err
			}
		}
	}
	switch len(renderers) {
	case 1:
		return renderers[0], nil
	case 0:
		return "", errors.New("could not find a shader renderer. Specify --renderer iris, oculus, or optifine")
	default:
		slices.Sort(renderers)
		return "", fmt.Errorf("multiple shader renderers found (%s). Specify --renderer", strings.Join(renderers, ", "))
	}
}

func (change ShaderPackChange) apply(root *os.Root, gameDir, name, renderer string, file gameOptionFile) (string, string, error) {
	props := decodeShaderSettings(file.data)
	if props == nil {
		return "", "", fmt.Errorf("invalid shader settings in %s", name)
	}
	selected := props.GetString("shaderPack", "")
	optiFine := renderer == "optifine"
	if optiFine && (selected == "OFF" || selected == "(off)") {
		selected = ""
	}
	enabled := selected != ""
	if optiFine {
		if !enabled {
			selected = readOptiFineSelection(root.FS(), filepath.ToSlash(gameDir))
		}
	} else {
		enabled = props.GetString("enableShaders", "true") != "false" && file.data != nil
		if selected == "(internal)" {
			selected = ""
		}
	}
	var options []shaderOption
	switch change.Action {
	case "select":
		entry, err := validateShaderPack(root, gameDir, change.Pack)
		if err != nil {
			return "", "", err
		}
		selected = entry.Name
		if selected == "(internal)" || (optiFine && (selected == "OFF" || selected == "(off)")) {
			return "", "", fmt.Errorf("pack name %q is reserved by the shader renderer", selected)
		}
		if optiFine && enabled {
			if err := checkGameOptionDestination(root, name); err != nil {
				return "", "", err
			}
		}
		if optiFine {
			if err := saveOptiFineSelection(root, gameDir, selected); err != nil {
				return "", "", err
			}
		}
		if !optiFine || enabled {
			options = append(options, shaderOption{"shaderPack", selected})
		}
		if !optiFine && file.data == nil {
			options = append(options, shaderOption{"enableShaders", "false"})
		}
	case "on":
		if selected == "" {
			return "", "", errors.New("select a shader pack before turning shaders on")
		}
		if selected != "(internal)" {
			if _, err := validateShaderPack(root, gameDir, selected); err != nil {
				return "", "", err
			}
		}
		enabled = true
		if optiFine {
			options = append(options, shaderOption{"shaderPack", selected})
		} else {
			options = append(options, shaderOption{"enableShaders", "true"})
		}
	case "off":
		enabled = false
		if optiFine {
			if err := checkGameOptionDestination(root, name); err != nil {
				return "", "", err
			}
			if selected != "" {
				if err := saveOptiFineSelection(root, gameDir, selected); err != nil {
					return "", "", err
				}
			}
			options = append(options, shaderOption{"shaderPack", "OFF"})
		} else {
			options = append(options, shaderOption{"enableShaders", "false"})
		}
	default:
		return "", "", errors.New("unknown shader pack change")
	}
	if len(options) > 0 {
		if err := file.write(root, name, setShaderOptions(file.data, options)); err != nil {
			return "", "", err
		}
	}
	if enabled {
		return selected, "On", nil
	}
	return selected, "Off", nil
}

func readOptiFineSelection(source fs.FS, gameDir string) string {
	var saved string
	if readPackJSON(source, path.Join(gameDir, optiFineSelectionFile), &saved) {
		return saved
	}
	return ""
}

func saveOptiFineSelection(root *os.Root, gameDir, selected string) error {
	name := filepath.Join(gameDir, optiFineSelectionFile)
	file, err := readGameOptionFile(root, name)
	if err != nil {
		return err
	}
	data, _ := json.Marshal(selected) // A string always marshals successfully.
	return file.write(root, name, append(data, '\n'))
}

func validateShaderPack(root *os.Root, gameDir, name string) (ContentEntry, error) {
	directory := filepath.Join(gameDir, string(ShaderPacks))
	entries, err := readContentEntries(root, directory, ShaderPacks)
	if err != nil {
		return ContentEntry{}, err
	}
	entry, err := findPack(entries, name)
	if err != nil {
		return ContentEntry{}, err
	}
	if entry.Directory {
		return entry, nil
	}
	file, archive := openPackArchive(root, filepath.Join(directory, entry.Name))
	if file != nil {
		defer func() { _ = file.Close() }()
		if shaderDirectory(archive) != "" {
			return entry, nil
		}
	}
	return ContentEntry{}, fmt.Errorf("shader pack %q has no readable shaders directory", entry.Name)
}
