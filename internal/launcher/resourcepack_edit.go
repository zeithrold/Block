package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// ApplyResourcePackOrder saves an editor's selection in highest-priority-first order.
func (w Workspace) ApplyResourcePackOrder(ctx context.Context, id, expectedDirectory string, original, desired []string) error {
	return w.withGameDirectoryLock(ctx, id, false, func(root *os.Root, gameDir string, _ bool, _ Manifest) error {
		if filepath.Join(w.root, gameDir) != expectedDirectory {
			return errors.New("game directory changed while editing; reopen the editor")
		}
		directory := filepath.Join(gameDir, string(ResourcePacks))
		entries, err := readContentEntries(root, directory, ResourcePacks)
		if err != nil {
			return err
		}
		name := filepath.Join(gameDir, "options.txt")
		file, err := readGameOptionFile(root, name)
		if err != nil {
			return err
		}
		options := minecraftOptions(file.data)
		format := resourcePackFormat(root, id)
		current, err := resourcePackOrder(options, entries, format)
		if err != nil {
			return err
		}
		if !slices.Equal(current, original) {
			return errors.New("resource pack selection changed while editing; reopen the editor")
		}
		options, err = applyEditedResourcePacks(root, directory, options, entries, format, current, desired)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		return file.write(root, name, []byte(options))
	})
}

func applyEditedResourcePacks(root *os.Root, directory string, options minecraftOptions, entries []ContentEntry, format packFormat, current, desired []string) (minecraftOptions, error) {
	desiredSet := make(map[string]bool, len(desired))
	var changes []ResourcePackChange
	for _, name := range desired {
		if desiredSet[name] {
			return options, fmt.Errorf("resource pack %q appears more than once", name)
		}
		desiredSet[name] = true
		if !slices.Contains(current, name) {
			changes = append(changes, ResourcePackChange{Action: "enable", Pack: name})
		}
	}
	for _, name := range current {
		if !desiredSet[name] {
			changes = append(changes, ResourcePackChange{Action: "disable", Pack: name})
		}
	}
	for _, change := range changes {
		entry, err := findPack(entries, change.Pack)
		if err != nil {
			return options, err
		}
		options, _, err = change.apply(root, directory, options, entries, entry, format)
		if err != nil {
			return options, err
		}
	}
	active, err := options.packList("resourcePacks")
	if err != nil {
		return options, err
	}
	bareIDs := options.usesBarePackIDs(format, active, entries)
	ids, indices := make(map[string]string), make([]int, 0, len(desired))
	for i, value := range active {
		if name, ok := localResourcePack(value, entries, bareIDs); ok {
			ids[name] = value
			indices = append(indices, i)
		}
	}
	if len(indices) != len(desired) {
		return options, errors.New("resource pack settings contain duplicate selections")
	}
	for i, index := range indices {
		active[index] = ids[desired[len(desired)-1-i]]
	}
	return options.setPackList("resourcePacks", active), nil
}
