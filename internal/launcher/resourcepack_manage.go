package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type PackChange struct {
	Name      string
	Directory string
	Shared    bool
	State     string
}

type ResourcePackChange struct {
	Action, Pack, Position, Reference string
}

func (w Workspace) ChangeResourcePack(ctx context.Context, id string, change ResourcePackChange) (PackChange, error) {
	var result PackChange
	err := w.withGameDirectoryLock(ctx, id, false, func(root *os.Root, gameDir string, shared bool, _ Manifest) error {
		directory := filepath.Join(gameDir, string(ResourcePacks))
		entries, err := readContentEntries(root, directory, ResourcePacks)
		if err != nil {
			return err
		}
		entry, err := findPack(entries, change.Pack)
		if err != nil {
			return err
		}
		name := filepath.Join(gameDir, "options.txt")
		file, err := readGameOptionFile(root, name)
		if err != nil {
			return err
		}
		format := resourcePackFormat(root, id)
		options, state, err := change.apply(root, directory, minecraftOptions(file.data), entries, entry, format)
		if err != nil {
			return err
		}
		if err := file.write(root, name, []byte(options)); err != nil {
			return err
		}
		result = PackChange{entry.Name, filepath.Join(w.root, gameDir), shared, state}
		return nil
	})
	return result, err
}

func resourcePackFormat(root *os.Root, id string) packFormat {
	if id != "" {
		if game, err := resolveVersion(root, id); err == nil {
			return clientPackFormat(root, versionFile(game.clientJarID, ".jar"))
		}
	}
	return packFormat{}
}

func resourcePackOrder(options minecraftOptions, entries []ContentEntry, format packFormat) ([]string, error) {
	active, err := options.packList("resourcePacks")
	if err != nil || active == nil {
		return nil, err
	}
	order := make([]string, 0, len(active))
	bareIDs := options.usesBarePackIDs(format, active, entries)
	seen := make(map[string]bool)
	for i := len(active) - 1; i >= 0; i-- {
		if name, ok := localResourcePack(active[i], entries, bareIDs); ok && !seen[name] {
			order = append(order, name)
			seen[name] = true
		}
	}
	return order, nil
}

func (change ResourcePackChange) apply(root *os.Root, directory string, options minecraftOptions, entries []ContentEntry, entry ContentEntry, format packFormat) (minecraftOptions, string, error) {
	active, err := options.packList("resourcePacks")
	if err != nil {
		return options, "", err
	}
	bareIDs := options.usesBarePackIDs(format, active, entries)
	match := func(value string) bool {
		name, ok := localResourcePack(value, entries, bareIDs)
		return ok && name == entry.Name
	}
	index := slices.IndexFunc(active, match)
	var state string
	switch change.Action {
	case "enable":
		if index >= 0 {
			return options, "Already enabled", nil
		}
		metadata := readResourcePackMetadata(root, directory, entry)
		if metadata.Pack.Format <= 0 && (len(metadata.Pack.Min) == 0 || len(metadata.Pack.Max) == 0) {
			return options, "", fmt.Errorf("resource pack %q has no readable pack format", entry.Name)
		}
		packID := "file/" + entry.Name
		if bareIDs {
			packID = entry.Name
		}
		active = append(active, packID)
		state = "Enabled"
		if compat := metadata.compatibility(format); compat == "Too old" || compat == "Too new" {
			incompatible, err := options.packList("incompatibleResourcePacks")
			if err != nil {
				return options, "", err
			}
			if !slices.ContainsFunc(incompatible, match) {
				options = options.setPackList("incompatibleResourcePacks", append(incompatible, packID))
			}
			state += " (" + strings.ToLower(compat) + ")"
		}
	case "disable":
		if index < 0 {
			return options, "Already disabled", nil
		}
		active = slices.DeleteFunc(active, match)
		incompatible, err := options.packList("incompatibleResourcePacks")
		if err != nil {
			return options, "", err
		}
		if slices.ContainsFunc(incompatible, match) {
			options = options.setPackList("incompatibleResourcePacks", slices.DeleteFunc(incompatible, match))
		}
		state = "Disabled"
	case "move":
		if index < 0 {
			return options, "", fmt.Errorf("enable resource pack %q before moving it", entry.Name)
		}
		packID := active[index]
		active = slices.DeleteFunc(active, match)
		place, err := resourcePackPosition(active, entries, bareIDs, change.Position, change.Reference)
		if err != nil {
			return options, "", err
		}
		if place < 0 {
			return options, "Already in position", nil
		}
		active = slices.Insert(active, place, packID)
		state = "Moved"
	default:
		return options, "", errors.New("unknown resource pack change")
	}
	return options.setPackList("resourcePacks", active), state, nil
}

func resourcePackPosition(active []string, entries []ContentEntry, bareIDs bool, position, reference string) (int, error) {
	switch position {
	case "top", "bottom":
		place := -1
		for i, value := range active {
			if _, ok := localResourcePack(value, entries, bareIDs); ok {
				if position == "bottom" {
					return i, nil
				}
				place = i + 1
			}
		}
		return place, nil
	case "before", "after":
		anchor, err := findPack(entries, reference)
		if err != nil {
			return 0, err
		}
		for i, value := range active {
			if name, ok := localResourcePack(value, entries, bareIDs); ok && name == anchor.Name {
				if position == "before" {
					return i + 1, nil
				}
				return i, nil
			}
		}
		return 0, fmt.Errorf("reference pack %q is not enabled", anchor.Name)
	default:
		return 0, errors.New("specify --before, --after, --top, or --bottom")
	}
}

func findPack(entries []ContentEntry, name string) (ContentEntry, error) {
	for _, entry := range entries {
		if entry.Name == name || (entry.Directory && entry.Name+"/" == name) {
			return entry, nil
		}
	}
	return ContentEntry{}, fmt.Errorf("pack %q was not found in the game directory", name)
}

type minecraftOptions string

func (o minecraftOptions) value(key string) (string, bool) {
	var value string
	var found bool
	for line := range strings.SplitSeq(string(o), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSuffix(line, "\r"), key+":"); ok {
			value, found = rest, true
		}
	}
	return value, found
}

func (o minecraftOptions) packList(key string) ([]string, error) {
	value, found := o.value(key)
	if !found {
		return nil, nil
	}
	var result []string
	if json.Unmarshal([]byte(value), &result) != nil || result == nil {
		return nil, fmt.Errorf("invalid %s in options.txt", key)
	}
	return result, nil
}

func (o minecraftOptions) setPackList(key string, packs []string) minecraftOptions {
	if packs == nil {
		packs = []string{}
	}
	value, _ := json.Marshal(packs) // A string slice always marshals successfully.
	line := key + ":" + string(value)
	lines := strings.Split(string(o), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], key+":") {
			if strings.HasSuffix(lines[i], "\r") {
				line += "\r"
			}
			lines[i] = line
			return minecraftOptions(strings.Join(lines, "\n"))
		}
	}
	newline := "\n"
	if strings.Contains(string(o), "\r\n") {
		newline = "\r\n"
	}
	if o != "" && !strings.HasSuffix(string(o), "\n") {
		o += minecraftOptions(newline)
	}
	return o + minecraftOptions(line+newline)
}

func (o minecraftOptions) usesBarePackIDs(format packFormat, active []string, entries []ContentEntry) bool {
	if slices.ContainsFunc(active, func(id string) bool { return strings.HasPrefix(id, "file/") }) {
		return false
	}
	if format.major > 0 && format.major <= 3 {
		return true
	}
	if raw, ok := o.value("version"); ok {
		if version, err := strconv.Atoi(raw); err == nil && version > 0 && version <= 1343 {
			return true
		}
	}
	return (format.major == 0 || format.major < 5) && slices.ContainsFunc(active, func(id string) bool {
		_, bare := localResourcePack(id, entries, true)
		return bare
	})
}

func localResourcePack(id string, entries []ContentEntry, bareIDs bool) (string, bool) {
	name, prefixed := strings.CutPrefix(id, "file/")
	if !prefixed && (!bareIDs || id == "vanilla" || id == "programmer_art" || id == "high_contrast") {
		return "", false
	}
	return name, slices.ContainsFunc(entries, func(entry ContentEntry) bool { return entry.Name == name })
}
