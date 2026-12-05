package launcher

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type ModDetails struct {
	ID, Name, Version, Metadata, Description, Status string
	Requirements                                     []ModRequirement
}

type ModRequirement struct {
	ID, Constraint string
}

type modVariant struct {
	ModDetails
	loader     string
	serverOnly bool
	aliases    []string
	nested     []string
	breaks     []ModRequirement
}

func fabricMetadata(data []byte) []modVariant {
	var mod struct {
		ID, Name, Version, Description, Environment string
		Depends                                     map[string]json.RawMessage
		Breaks                                      map[string]json.RawMessage
		Provides                                    []string
		Jars                                        []struct{ File string }
	}
	if json.Unmarshal(data, &mod) != nil || mod.ID == "" {
		return nil
	}
	result := modVariant{
		loader: "fabric", serverOnly: mod.Environment == "server", aliases: mod.Provides, breaks: fabricRequirements(mod.Breaks),
		ModDetails: ModDetails{ID: mod.ID, Name: mod.Name, Version: mod.Version, Description: mod.Description, Metadata: "Fabric"},
	}
	result.Requirements = fabricRequirements(mod.Depends)
	for _, jar := range mod.Jars {
		result.nested = append(result.nested, jar.File)
	}
	return []modVariant{result}
}

func fabricRequirements(deps map[string]json.RawMessage) []ModRequirement {
	var requirements []ModRequirement
	for id, raw := range deps {
		var constraint string
		var alternatives []string
		switch {
		case json.Unmarshal(raw, &constraint) == nil && constraint != "":
		case json.Unmarshal(raw, &alternatives) == nil && len(alternatives) > 0:
			// Keep the original alternatives and their OR semantics.
			constraint = strings.Join(alternatives, " || ")
		default:
			continue
		}
		requirements = append(requirements, ModRequirement{id, constraint})
	}
	slices.SortFunc(requirements, func(a, b ModRequirement) int { return strings.Compare(a.ID, b.ID) })
	return requirements
}

func forgeMetadata(data []byte, source fs.FS, loader string) []modVariant {
	var metadata struct {
		Mods []struct {
			ID          string `toml:"modId"`
			Name        string `toml:"displayName"`
			Version     string `toml:"version"`
			Description string `toml:"description"`
		} `toml:"mods"`
		Dependencies map[string][]struct {
			ID        string `toml:"modId"`
			Range     string `toml:"versionRange"`
			Mandatory bool   `toml:"mandatory"`
			Type      string `toml:"type"`
			Side      string `toml:"side"`
		} `toml:"dependencies"`
	}
	if toml.Unmarshal(data, &metadata) != nil {
		return nil
	}
	var variants []modVariant
	var implementationVersion string
	var versionRead bool
	for _, mod := range metadata.Mods {
		if mod.ID == "" {
			continue
		}
		result := modVariant{loader: loader, ModDetails: ModDetails{
			ID: mod.ID, Name: mod.Name, Version: mod.Version, Description: mod.Description, Metadata: loaderName(loader),
		}}
		if result.Version == "${file.jarVersion}" {
			if !versionRead {
				implementationVersion = jarImplementationVersion(source)
				versionRead = true
			}
			result.Version = implementationVersion
		}
		for _, dep := range metadata.Dependencies[mod.ID] {
			if dep.ID == "" || strings.EqualFold(dep.Side, "server") {
				continue
			}
			if dep.Type == "incompatible" {
				result.breaks = append(result.breaks, ModRequirement{dep.ID, dep.Range})
				continue
			}
			if !dep.Mandatory && dep.Type != "required" {
				continue
			}
			result.Requirements = append(result.Requirements, ModRequirement{dep.ID, dep.Range})
			// Early NeoForge used the same metadata path as Forge.
			if loader == "forge" && dep.ID == "neoforge" {
				result.loader = "neoforge"
				result.Metadata = "NeoForge"
			}
		}
		variants = append(variants, result)
	}
	return variants
}

func jarImplementationVersion(source fs.FS) string {
	manifest := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(readPackData(source, "META-INF/MANIFEST.MF")))
	head, _, _ := strings.Cut(manifest, "\n\n")
	for line := range strings.SplitSeq(strings.ReplaceAll(head, "\n ", ""), "\n") {
		if key, value, ok := strings.Cut(line, ":"); ok && strings.EqualFold(key, "Implementation-Version") {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func legacyForgeMetadata(data []byte) []modVariant {
	type legacyMod struct {
		Name, Version, Description string
		ModID                      string `json:"modid"`
	}
	var mods []legacyMod
	if json.Unmarshal(data, &mods) != nil {
		var metadata struct{ ModList []legacyMod }
		if json.Unmarshal(data, &metadata) != nil {
			return nil
		}
		mods = metadata.ModList
	}
	var variants []modVariant
	for _, mod := range mods {
		if mod.ModID != "" {
			variants = append(variants, modVariant{loader: "legacy-forge", ModDetails: ModDetails{
				ID: mod.ModID, Name: mod.Name, Version: mod.Version, Description: mod.Description, Metadata: "Legacy Forge",
			}})
		}
	}
	return variants
}
