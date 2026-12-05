package engine

import (
	"context"

	"github.com/zeithrold/block/internal/launcher"
)

type (
	InstalledVersion    = launcher.Candidate
	ContentKind         = launcher.ContentKind
	ContentList         = launcher.ContentList
	ContentEntry        = launcher.ContentEntry
	ResourcePackDetails = launcher.ResourcePackDetails
	ModDetails          = launcher.ModDetails
	ModChange           = launcher.ModChange
	ModEdit             = launcher.ModEdit
	ResourcePackChange  = launcher.ResourcePackChange
	ShaderPackChange    = launcher.ShaderPackChange
	PackChange          = launcher.PackChange
)

const (
	Mods          = launcher.Mods
	ResourcePacks = launcher.ResourcePacks
	ShaderPacks   = launcher.ShaderPacks
)

func (e *Engine) InstalledVersions() ([]InstalledVersion, error) { return e.workspace.Discover() }

func (e *Engine) ListContent(game string, kind ContentKind) (ContentList, error) {
	return e.workspace.ListContent(game, kind)
}

func (e *Engine) FindMods(game, query string) ([]ContentEntry, error) {
	list, err := e.workspace.ListContent(game, Mods)
	if err != nil {
		return nil, err
	}
	return launcher.FindModFiles(list.Entries, query)
}

func (e *Engine) SetModEnabled(ctx context.Context, game, selector string, enabled bool) (ModChange, error) {
	return e.workspace.SetModEnabled(ctx, game, selector, enabled)
}

func (e *Engine) InstallMod(ctx context.Context, game, source string) (ModChange, error) {
	return e.workspace.InstallMod(ctx, game, source)
}

func (e *Engine) ApplyModEdits(ctx context.Context, game, expectedDirectory string, changes []ModEdit) error {
	return e.workspace.ApplyModEdits(ctx, game, expectedDirectory, changes)
}

func (e *Engine) ChangeResourcePack(ctx context.Context, game string, change ResourcePackChange) (PackChange, error) {
	return e.workspace.ChangeResourcePack(ctx, game, change)
}

func (e *Engine) ApplyResourcePackOrder(ctx context.Context, game, expectedDirectory string, original, desired []string) error {
	return e.workspace.ApplyResourcePackOrder(ctx, game, expectedDirectory, original, desired)
}

func (e *Engine) ChangeShaderPack(ctx context.Context, game string, change ShaderPackChange) (PackChange, error) {
	return e.workspace.ChangeShaderPack(ctx, game, change)
}
