package engine

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/curseforge"
	"github.com/zeithrold/block/internal/gameinstall"
	"github.com/zeithrold/block/internal/modpack"
)

type ImportRequest struct {
	Archive  string
	Name     string
	FilesDir string
}

type ImportResult struct {
	Name     string
	Modrinth int
	Optional int
}

type ImportPreview struct {
	ImportResult
	Pack, Version, Source       string
	Minecraft, ModLoader        string
	GameDirectory               string
	Ready, Downloads, Overrides int
}

type MissingFile struct {
	Name, Page, Checksum, Reason string
}

type MissingFilesError struct{ Files []MissingFile }

func (*MissingFilesError) Error() string { return "modpack import is missing required files" }

type SupplementRequest struct {
	FilesDir string
	Missing  []MissingFile
}

type ImportTask struct{ TaskHandle }

// Supplement returns the request identified by the current task snapshot.
func (t ImportTask) Supplement(id InputRequestID) (SupplementRequest, bool) {
	request, ok := t.inputPayload(id).(SupplementRequest)
	request.Missing = slices.Clone(request.Missing)
	return request, ok
}

// SupplyFiles resumes this request with the supplied directory. Submitting the
// same directory retries downloads and rechecks its contents.
func (t ImportTask) SupplyFiles(id InputRequestID, dir string) error {
	return t.submitInput(id, dir)
}

func (t ImportTask) Result() (ImportResult, bool) {
	select {
	case <-t.task.done:
		if t.task.err == nil {
			result, ok := t.task.result.(ImportResult)
			return result, ok
		}
	default:
	}
	return ImportResult{}, false
}

// InspectImport previews the import without creating a workspace or installing
// files. When available, the preview accompanies missing files or a workspace
// configuration error.
func (e *Engine) InspectImport(ctx context.Context, request ImportRequest) (*ImportPreview, error) {
	pack, err := modpack.Open(request.Archive)
	if err != nil {
		return nil, err
	}
	defer func() { _ = pack.Close() }()
	resolved, err := e.resolveImport(ctx, request, pack, true)
	if err != nil {
		return nil, err
	}
	_, summary, err := resolved.plan.Prepare(ctx, e.workspace.Root(), request.FilesDir, resolved.client, true)
	if err != nil {
		return nil, err
	}
	_, optional, overrides := pack.FileCounts()
	preview := &ImportPreview{
		ImportResult:  ImportResult{Name: resolved.name, Modrinth: summary.Modrinth, Optional: optional},
		Pack:          pack.Name,
		Version:       pack.Version,
		Source:        pack.Source,
		Minecraft:     pack.Minecraft,
		ModLoader:     resolved.loader,
		GameDirectory: filepath.Join(e.workspace.Root(), "versions", resolved.name),
		Ready:         summary.Ready,
		Downloads:     summary.Downloads,
		Overrides:     overrides,
	}
	if len(summary.Missing) != 0 {
		return preview, &MissingFilesError{Files: missingFiles(summary.Missing)}
	}
	return preview, e.workspace.CheckPackIsolation()
}

// StartImport begins an import. When allowInput is false, missing files end the
// task with MissingFilesError. Otherwise the task waits for a response or cancellation.
func (e *Engine) StartImport(ctx context.Context, request ImportRequest, allowInput bool) (ImportTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Import modpack",
		work: func(run taskRun) (any, error) { return e.importPack(run, request, allowInput) },
	})
	return ImportTask{task}, err
}

type resolvedImport struct {
	name, loader string
	plan         modpack.Plan
	client       curseforge.Client
}

func (e *Engine) resolveImport(ctx context.Context, request ImportRequest, pack *modpack.Pack, preview bool) (resolvedImport, error) {
	name := request.Name
	if name == "" {
		name = defaultPackName(pack.Name)
	}
	if !preview {
		if err := e.workspace.CheckPackIsolation(); err != nil {
			return resolvedImport{}, err
		}
	}
	loader, err := gameinstall.ParseLoader(pack.ModLoader)
	if err != nil {
		return resolvedImport{}, fmt.Errorf("modpack requires %q: %w", pack.ModLoader, err)
	}
	if !preview {
		if err := gameinstall.CheckDestination(e.workspace, name); err != nil {
			return resolvedImport{}, err
		}
	}
	var client curseforge.Client
	if pack.NeedsCurseForgeKey() {
		client, err = curseforge.New(buildconfig.CurseForgeAPIKey)
		if err != nil {
			return resolvedImport{}, err
		}
	}
	plan, err := pack.Resolve(ctx, name, client)
	return resolvedImport{name, loader.String(), plan, client}, err
}

type preparedPack struct {
	content modpack.Prepared
	summary modpack.Summary
}

func (e *Engine) importPack(run taskRun, request ImportRequest, allowInput bool) (ImportResult, error) {
	run.report("Resolving modpack")
	pack, err := modpack.Open(request.Archive)
	if err != nil {
		return ImportResult{}, err
	}
	defer func() { _ = pack.Close() }()
	resolved, err := e.resolveImport(run.ctx, request, pack, false)
	if err != nil {
		return ImportResult{}, err
	}
	files, err := e.preparePack(run, resolved, request.FilesDir, allowInput)
	if err != nil {
		return ImportResult{}, err
	}
	run.report("Resolving Minecraft version")
	plan, err := e.catalog.PlanCreate(run.ctx, e.workspace, gameinstall.Request{
		Name: resolved.name, Version: pack.Minecraft, ModLoader: resolved.loader,
	})
	if err != nil {
		return ImportResult{}, err
	}
	game, err := e.prepareGame(run, plan)
	if err != nil {
		return ImportResult{}, err
	}
	run.report("Checking and saving modpack")
	if err := e.catalog.PublishImport(run.ctx, plan, game.base, game.loader, pack.Modpack, files.content.Install, run.commit); err != nil {
		return ImportResult{}, err
	}
	return ImportResult{Name: resolved.name, Modrinth: files.summary.Modrinth, Optional: pack.Optional}, nil
}

func (e *Engine) preparePack(run taskRun, resolved resolvedImport, dir string, allowInput bool) (preparedPack, error) {
	modrinth := 0
	for {
		run.report("Checking modpack files")
		directory := dir
		files, err := require(run, "Prepare modpack files", "", func(dependency taskRun) (preparedPack, error) {
			dependency.report("Checking modpack files")
			ready, summary, err := resolved.plan.Prepare(dependency.ctx, e.workspace.Root(), directory, resolved.client, false)
			return preparedPack{ready, summary}, err
		})
		if err != nil {
			return preparedPack{}, err
		}
		modrinth += files.summary.Modrinth
		if len(files.summary.Missing) == 0 {
			files.summary.Modrinth = modrinth
			return files, nil
		}
		missing := missingFiles(files.summary.Missing)
		if !allowInput {
			return preparedPack{}, &MissingFilesError{Files: missing}
		}
		run.report("Waiting for supplementary files")
		reply, err := run.awaitInput(SupplementRequest{FilesDir: dir, Missing: missing})
		if err != nil {
			return preparedPack{}, err
		}
		var ok bool
		dir, ok = reply.(string)
		if !ok {
			return preparedPack{}, errors.New("invalid response to the supplementary files request")
		}
	}
}

func missingFiles(files []modpack.Missing) []MissingFile {
	missing := make([]MissingFile, len(files))
	for i, file := range files {
		missing[i] = MissingFile(file)
	}
	return missing
}

func defaultPackName(name string) string {
	var label strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), r == '-', r == '_', r == '.':
			label.WriteRune(r)
		case label.Len() != 0:
			s := label.String()
			if s[len(s)-1] != '-' {
				label.WriteByte('-')
			}
		}
		if label.Len() >= 100 {
			break
		}
	}
	value := strings.Trim(label.String(), "-.")
	if value == "" {
		return "modpack"
	}
	// Use the same fallback on all systems for common reserved Windows names.
	stem, _, _ := strings.Cut(strings.ToUpper(value), ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL":
		return "pack-" + value
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) {
		return "pack-" + value
	}
	return value
}
