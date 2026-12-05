package launcher

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type modTarget struct {
	loader, loaderVersion, minecraft string
}

func loaderName(loader string) string {
	switch loader {
	case "fabric":
		return "Fabric"
	case "forge", "legacy-forge":
		return "Forge"
	case "neoforge":
		return "NeoForge"
	case "quilt":
		return "Quilt"
	case "none":
		return "Vanilla"
	default:
		return ""
	}
}

func (t modTarget) label() string {
	name := loaderName(t.loader)
	if name != "" && t.loaderVersion != "" {
		return name + " " + t.loaderVersion
	}
	return name
}

func identifyModTarget(root *os.Root, game version) modTarget {
	var target modTarget
	if created := game.manifest.Block; created != nil {
		target.minecraft = created.Minecraft
		target.loader, target.loaderVersion, _ = strings.Cut(created.ModLoader, "-")
	}
	if target.loader == "" {
		for _, library := range game.manifest.Libraries {
			group, components, _ := strings.Cut(library.Name, ":")
			artifact, release, _ := strings.Cut(components, ":")
			release, _, _ = strings.Cut(release, ":")
			switch group + ":" + artifact {
			case "net.fabricmc:fabric-loader":
				target.loader, target.loaderVersion = "fabric", release
			case "net.minecraftforge:forge":
				_, build, _ := strings.Cut(release, "-")
				target.loader, target.loaderVersion = "forge", build
			case "net.neoforged:forge", "net.neoforged:neoforge":
				target.loader, target.loaderVersion = "neoforge", release
			case "org.quiltmc:quilt-loader":
				target.loader, target.loaderVersion = "quilt", release
			}
		}
	}
	if target.minecraft == "" && game.clientJarID != "" {
		var metadata struct{ ID string }
		if readArchiveJSON(root, versionFile(game.clientJarID, ".jar"), "version.json", &metadata) {
			target.minecraft = metadata.ID
		}
		if target.minecraft == "" {
			if _, numeric := parseModVersion(game.baseID); numeric {
				target.minecraft = game.baseID
			}
		}
	}
	return target
}

type modFile struct {
	entry    ContentEntry
	variants []modVariant
	problem  string
}

func readMods(root *os.Root, gameDir, directory string, created *CreatedGame, target modTarget, entries []ContentEntry) []ContentEntry {
	var files []modFile
	var connector bool
	for _, entry := range entries {
		file := inspectModFile(root, directory, entry, created)
		files = append(files, file)
		if file.isConnector() {
			connector = true
		}
	}
	var fabricOverrides bool
	if target.loader == "fabric" {
		_, err := root.Stat(filepath.Join(gameDir, "config", "fabric_loader_dependencies.json"))
		fabricOverrides = !errors.Is(err, fs.ErrNotExist)
	}
	var result []ContentEntry
	for _, file := range files {
		result = append(result, file.rows(target, connector, fabricOverrides)...)
	}
	slices.SortStableFunc(result, func(a, b ContentEntry) int {
		return strings.Compare(strings.ToLower(a.Mod.Name), strings.ToLower(b.Mod.Name))
	})
	return result
}

func (f modFile) isConnector() bool {
	return !f.entry.Disabled && slices.ContainsFunc(f.variants, func(mod modVariant) bool { return mod.ID == "connector" && mod.loader != "fabric" })
}

func inspectModFile(root *os.Root, directory string, entry ContentEntry, created *CreatedGame) modFile {
	result := modFile{entry: entry}
	file, archive := openPackArchive(root, filepath.Join(directory, entry.Name))
	if file == nil {
		result.problem = "Unreadable (could not read JAR)"
		return result
	}
	defer func() { _ = file.Close() }()
	variants, metadataPresent := inspectModMetadata(archive)
	result.variants = variants
	if len(result.variants) != 0 {
		return result
	}
	if created != nil && created.OptiFineMod != "" && strings.TrimSuffix(entry.Name, ".disabled") == created.OptiFineMod {
		result.variants = []modVariant{{loader: "forge", ModDetails: ModDetails{
			ID: "optifine", Name: "OptiFine", Version: created.OptiFine, Metadata: "Block installation",
		}}}
		return result
	}
	result.problem = "Unrecognized (missing mod metadata)"
	if metadataPresent {
		result.problem = "Unrecognized (invalid mod metadata)"
	}
	return result
}

func inspectModMetadata(archive fs.FS) ([]modVariant, bool) {
	paths := []string{"fabric.mod.json", "META-INF/neoforge.mods.toml", "META-INF/mods.toml", "mcmod.info"}
	var variants []modVariant
	var metadataPresent bool
	for _, path := range paths {
		if _, err := fs.Stat(archive, path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		metadataPresent = true
		data := readPackData(archive, path)
		switch path {
		case "fabric.mod.json":
			variants = append(variants, fabricMetadata(data)...)
		case "META-INF/neoforge.mods.toml":
			variants = append(variants, forgeMetadata(data, archive, "neoforge")...)
		case "META-INF/mods.toml":
			variants = append(variants, forgeMetadata(data, archive, "forge")...)
		case "mcmod.info":
			variants = append(variants, legacyForgeMetadata(data)...)
		}
	}
	return variants, metadataPresent
}

func (f modFile) rows(target modTarget, connector, fabricOverrides bool) []ContentEntry {
	if len(f.variants) == 0 {
		entry := f.entry
		entry.Mod = ModDetails{Name: entry.Name, Status: f.problem}
		if entry.Disabled {
			entry.Mod.Status = "Disabled"
		}
		return []ContentEntry{entry}
	}
	byID := make(map[string][]modVariant)
	var ids []string
	for _, variant := range f.variants {
		if len(byID[variant.ID]) == 0 {
			ids = append(ids, variant.ID)
		}
		byID[variant.ID] = append(byID[variant.ID], variant)
	}
	result := make([]ContentEntry, 0, len(ids))
	for _, id := range ids {
		variants := byID[id]
		chosen := variants[0]
		status := "Present"
		if target.loader != "" {
			index := slices.IndexFunc(variants, func(v modVariant) bool { return v.loader == target.loader })
			if index < 0 {
				index = slices.IndexFunc(variants, func(v modVariant) bool { return v.supportsLoader(target, connector) })
			}
			if index >= 0 {
				chosen = variants[index]
				status = chosen.targetStatus(target, fabricOverrides)
			} else {
				var names []string
				for _, variant := range variants {
					if loader := loaderName(variant.loader); !slices.Contains(names, loader) {
						names = append(names, loader)
					}
				}
				status = "Incompatible (requires " + strings.Join(names, " or ") + ")"
			}
		}
		entry := f.entry
		entry.Mod = chosen.ModDetails
		if entry.Mod.Name == "" {
			entry.Mod.Name = id
		}
		entry.Mod.Status = status
		if entry.Disabled {
			entry.Mod.Status = "Disabled"
		}
		result = append(result, entry)
	}
	return result
}

func (v modVariant) supportsLoader(target modTarget, connector bool) bool {
	switch v.loader {
	case "fabric":
		return target.loader == "fabric" || target.loader == "quilt" || (connector && (target.loader == "forge" || target.loader == "neoforge"))
	case "legacy-forge":
		return target.loader == "forge"
	case "forge":
		if target.loader == "neoforge" {
			// NeoForge used mods.toml before switching to neoforge.mods.toml.
			game, known := parseModVersion(target.minecraft)
			minimum := modVersion{1, 20, 5}
			return !known || slices.Compare(game[:], minimum[:]) < 0
		}
	}
	return v.loader == target.loader
}

func (v modVariant) targetStatus(target modTarget, fabricOverrides bool) string {
	if v.loader == "fabric" && target.loader != "fabric" {
		return "Present"
	}
	if v.serverOnly {
		return "Incompatible (server-only mod)"
	}
	if v.loader == "fabric" && fabricOverrides {
		return "Present"
	}
	for _, dep := range v.Requirements {
		var current, name string
		switch dep.ID {
		case "minecraft":
			current, name = target.minecraft, "Minecraft"
		case target.loader, target.loader + "loader":
			current, name = target.loaderVersion, loaderName(target.loader)
		default:
			continue
		}
		version, ok := parseModVersion(current)
		if !ok {
			continue
		}
		check := mavenVersionMatch
		if v.loader == "fabric" {
			check = fabricVersionMatch
		}
		if check(version, dep.Constraint) == versionMismatch {
			return "Incompatible (requires " + name + " " + displayModRange(dep.Constraint) + ")"
		}
	}
	return "Present"
}
