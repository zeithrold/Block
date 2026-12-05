package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

type ModEdit struct {
	File    string
	Enabled bool
}

func (w Workspace) ApplyModEdits(ctx context.Context, id, expectedDirectory string, changes []ModEdit) error {
	return w.withGameDirectoryLock(ctx, id, false, func(root *os.Root, gameDir string, _ bool, _ Manifest) error {
		if filepath.Join(w.root, gameDir) != expectedDirectory {
			return errors.New("game directory changed while editing; reopen the editor")
		}
		directory := filepath.Join(gameDir, string(Mods))
		files, err := readContentEntries(root, directory, Mods)
		if err != nil {
			return err
		}
		seen := make(map[string]bool, len(changes))
		moves := make([]modMove, 0, len(changes))
		for _, change := range changes {
			index := slices.IndexFunc(files, func(file ContentEntry) bool { return file.Name == change.File })
			if index < 0 || files[index].Disabled != change.Enabled {
				return fmt.Errorf("mod file %q changed while editing; reopen the editor", change.File)
			}
			if seen[change.File] {
				return fmt.Errorf("mod file %q appears more than once", change.File)
			}
			seen[change.File] = true
			moves = append(moves, planModMove(directory, change.File, change.Enabled))
		}
		return applyModMoves(ctx, root, moves)
	})
}

type modMove struct{ source, target string }

func planModMove(directory, source string, enabled bool) modMove {
	target := source + ".disabled"
	if enabled {
		target = source[:len(source)-len(".disabled")]
	}
	return modMove{filepath.Join(directory, source), filepath.Join(directory, target)}
}

func applyModMoves(ctx context.Context, root *os.Root, moves []modMove) error {
	for _, move := range moves {
		if err := vacantModPath(root, move.target); err != nil {
			return err
		}
	}
	for i, move := range moves {
		if err := ctx.Err(); err != nil {
			return errors.Join(err, rollbackModMoves(root, moves[:i], 0))
		}
		if err := linkModFile(root, move.source, move.target); err != nil {
			return errors.Join(err, rollbackModMoves(root, moves[:i], 0))
		}
	}
	if err := ctx.Err(); err != nil {
		return errors.Join(err, rollbackModMoves(root, moves, 0))
	}
	for i, move := range moves {
		if err := root.Remove(move.source); err != nil {
			return errors.Join(err, rollbackModMoves(root, moves, i))
		}
	}
	return nil
}

func rollbackModMoves(root *os.Root, moves []modMove, removed int) error {
	var result error
	for i, move := range moves {
		if i < removed {
			if err := linkModFile(root, move.target, move.source); err != nil {
				result = errors.Join(result, err)
				continue // Preserve the new filename when the old one could not be restored.
			}
		}
		result = errors.Join(result, root.Remove(move.target))
	}
	return result
}
