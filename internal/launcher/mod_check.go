package launcher

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type Diagnostic struct {
	Check, State, Reason string
}

func (w Workspace) CheckMods(ctx context.Context, id string) ([]Diagnostic, error) {
	settings, err := w.readSettings()
	if err != nil {
		return nil, err
	}
	if settings.Launch.DataMode == "isolated" && id == "" {
		return nil, errors.New("specify --game <name> in isolated mode. Use block-cli versions list to find local game names")
	}
	root, err := os.OpenRoot(w.root)
	if id == "" && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	var game version
	if id != "" {
		game, err = resolveVersion(root, id)
		if err != nil {
			return nil, err
		}
	}
	return checkMods(ctx, root, gameDirectory(id, settings.Launch.DataMode), game)
}

func checkMods(ctx context.Context, root *os.Root, gameDir string, game version) ([]Diagnostic, error) {
	directory := filepath.Join(gameDir, string(Mods))
	entries, err := readContentEntries(root, directory, Mods)
	if err != nil {
		return nil, err
	}
	var files []modFile
	var connector bool
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !entry.Disabled {
			file := inspectModFile(root, directory, entry, game.manifest.Block)
			files = append(files, file)
			connector = connector || file.isConnector()
		}
	}
	if len(files) == 0 {
		return nil, nil
	}
	target := identifyModTarget(root, game)
	_, overridesErr := root.Stat(filepath.Join(gameDir, "config", "fabric_loader_dependencies.json"))
	overrides := target.loader == "fabric" && !errors.Is(overridesErr, fs.ErrNotExist)
	var report []Diagnostic
	topIDs := make(map[string][]string)
	for _, file := range files {
		if file.problem != "" {
			report = append(report, Diagnostic{file.entry.Name, "Warning", file.problem})
		}
		for _, entry := range file.rows(target, connector, overrides) {
			usesLoader := target.loader != "" && slices.ContainsFunc(file.variants, func(mod modVariant) bool {
				return mod.ID == entry.Mod.ID && !mod.serverOnly && mod.supportsLoader(target, connector)
			})
			if usesLoader {
				topIDs[entry.Mod.ID] = append(topIDs[entry.Mod.ID], entry.Name)
			}
			if detail, ok := strings.CutPrefix(entry.Mod.Status, "Incompatible ("); ok {
				state := "Warning"
				if usesLoader {
					state = "Error"
				}
				report = append(report, Diagnostic{entry.Mod.ID, state, strings.TrimSuffix(detail, ")") + " in " + entry.Name})
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(topIDs)) {
		if files := topIDs[id]; len(files) > 1 {
			report = append(report, Diagnostic{id, "Error", "duplicate mod ID in " + strings.Join(files, ", ")})
		}
	}
	switch {
	case target.loader == "":
		return append(report, Diagnostic{"Dependencies", "Warning", "the game loader could not be determined"}), nil
	case target.loader == "none":
		return report, nil
	case overrides:
		return append(report, Diagnostic{"Dependencies", "Warning", "Fabric dependency overrides are configured"}), nil
	case connector && (target.loader == "forge" || target.loader == "neoforge"):
		return append(report, Diagnostic{"Dependencies", "Warning", "Sinytra Connector changes Fabric dependency resolution"}), nil
	case target.loader == "quilt":
		return append(report, Diagnostic{"Dependencies", "Warning", "Quilt dependency resolution is not checked"}), nil
	}
	scan := modDependencyScan{target: target, providers: make(map[string][]modProvider), budget: 256 << 20}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		jar, archive := openPackArchive(root, filepath.Join(directory, file.entry.Name))
		if jar == nil {
			scan.incomplete = true
			continue
		}
		scan.visit(archive, file.entry.Name, file.variants, 0)
		_ = jar.Close()
	}
	return append(report, scan.diagnostics()...), ctx.Err()
}

type modProvider struct {
	mod      modVariant
	file     string
	embedded bool
}

type modDependencyScan struct {
	target     modTarget
	providers  map[string][]modProvider
	mods       []modProvider
	budget     int64
	archives   int
	incomplete bool
}

func (s *modDependencyScan) visit(archive fs.FS, filename string, variants []modVariant, depth int) {
	selected := make(map[string]modVariant)
	for _, mod := range variants {
		if mod.serverOnly || !mod.supportsLoader(s.target, false) {
			continue
		}
		if _, found := selected[mod.ID]; !found || mod.loader == s.target.loader {
			selected[mod.ID] = mod
		}
	}
	var nested []string
	for _, id := range slices.Sorted(maps.Keys(selected)) {
		mod := selected[id]
		provider := modProvider{mod, filename, depth > 0}
		s.mods = append(s.mods, provider)
		s.providers[id] = append(s.providers[id], provider)
		for _, alias := range mod.aliases {
			if alias != "" && alias != id {
				s.providers[alias] = append(s.providers[alias], provider)
			}
		}
		nested = append(nested, mod.nested...)
	}
	if s.target.loader == "forge" || s.target.loader == "neoforge" {
		const metadata = "META-INF/jarjar/metadata.json"
		var manifest struct{ Jars []struct{ Path string } }
		if _, err := fs.Stat(archive, metadata); err == nil {
			if !readPackJSON(archive, metadata, &manifest) {
				s.incomplete = true
			}
			for _, entry := range manifest.Jars {
				nested = append(nested, entry.Path)
			}
		}
	}
	slices.Sort(nested)
	for _, name := range slices.Compact(nested) {
		if depth >= 8 || s.archives >= 1024 || s.budget <= 0 {
			s.incomplete = true
			return
		}
		s.archives++
		data, err := readNestedMod(archive, name, min(s.budget, 64<<20))
		s.budget -= int64(len(data))
		if err != nil {
			s.incomplete = true
			continue
		}
		jar, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			s.incomplete = true
			continue
		}
		mods, _ := inspectModMetadata(jar)
		s.visit(jar, filename+"!/"+name, mods, depth+1)
	}
}

func readNestedMod(source fs.FS, name string, limit int64) ([]byte, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, fs.ErrInvalid
	}
	info, err := fs.Stat(source, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fs.ErrInvalid
	}
	file, err := source.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if int64(len(data)) > limit {
		return data, fs.ErrInvalid
	}
	return data, err
}

func (s *modDependencyScan) diagnostics() []Diagnostic {
	var report []Diagnostic
	if s.incomplete {
		report = append(report, Diagnostic{"Dependencies", "Warning", "some JARs could not be inspected"})
	}
	for _, provider := range s.mods {
		state := "Error"
		if provider.embedded {
			state = "Warning"
		}
		for _, dep := range provider.mod.Requirements {
			if platformModID(dep.ID) {
				continue
			}
			found := s.providers[dep.ID]
			switch {
			case len(found) == 0 && !s.incomplete:
				report = append(report, Diagnostic{provider.mod.ID, state, "missing dependency " + dep.ID + " in " + provider.file})
			case !s.incomplete && len(found) > 0 && providersMismatch(found, provider.mod.loader, dep.Constraint):
				report = append(report, Diagnostic{provider.mod.ID, state, "requires " + dep.ID + " " + dep.Constraint + " in " + provider.file})
			}
		}
		for _, conflict := range provider.mod.breaks {
			for _, other := range s.providers[conflict.ID] {
				if other.mod.ID == provider.mod.ID && other.file == provider.file {
					continue
				}
				if matchModDependency(other.mod.Version, provider.mod.loader, conflict.Constraint) == versionMatches {
					state := "Error"
					if other.embedded || provider.embedded {
						state = "Warning"
					}
					report = append(report, Diagnostic{provider.mod.ID, state, fmt.Sprintf("conflicts with %s %s in %s", other.mod.ID, other.mod.Version, other.file)})
				}
			}
		}
	}
	return report
}

func platformModID(id string) bool {
	switch id {
	case "minecraft", "java", "fabricloader", "quilt_loader", "forge", "neoforge":
		return true
	default:
		return false
	}
}

func providersMismatch(providers []modProvider, loader, constraint string) bool {
	for _, provider := range providers {
		if matchModDependency(provider.mod.Version, loader, constraint) != versionMismatch {
			return false
		}
	}
	return true
}

func matchModDependency(version, loader, constraint string) versionMatch {
	if constraint == "" || constraint == "*" {
		return versionMatches
	}
	if loader == "fabric" {
		version, _, _ = strings.Cut(version, "+")
	}
	current, ok := parseModVersion(version)
	if !ok {
		return versionUnknown
	}
	if loader == "fabric" {
		return fabricVersionMatch(current, constraint)
	}
	return mavenVersionMatch(current, constraint)
}
