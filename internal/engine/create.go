package engine

import (
	"context"

	"github.com/zeithrold/block/internal/gameinstall"
	"github.com/zeithrold/block/internal/launcher"
)

type CreateRequest struct {
	Name        string
	Version     string
	ModLoader   string
	OptiFine    string
	OptiFineJar string
}

func ValidGameName(name string) bool { return launcher.ValidVersionID(name) }

func SupportsOptiFine(modLoader string) (bool, error) {
	loader, err := gameinstall.ParseLoader(modLoader)
	return loader.SupportsOptiFine(), err
}

func (e *Engine) Versions(ctx context.Context) ([]string, error) {
	releases, err := e.catalog.Versions(ctx)
	if err != nil {
		return nil, err
	}
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		if launcher.ValidVersionID(release.ID) {
			versions = append(versions, release.ID)
		}
	}
	return versions, nil
}

func (e *Engine) LoaderVersions(ctx context.Context, kind, minecraft string) ([]string, error) {
	return e.catalog.LoaderVersions(ctx, kind, minecraft)
}

func (e *Engine) OptiFineVersions(ctx context.Context, minecraft, modLoader string) ([]string, error) {
	loader, err := gameinstall.ParseLoader(modLoader)
	if err != nil {
		return nil, err
	}
	releases, err := e.catalog.OptiFineVersions(ctx, minecraft, loader)
	if err != nil {
		return nil, err
	}
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		versions = append(versions, release.Build)
	}
	return versions, nil
}

func (e *Engine) StartCreate(ctx context.Context, request CreateRequest) (TaskHandle, error) {
	return e.tasks.start(ctx, taskSpec{
		name: "Create game",
		work: func(run taskRun) (any, error) { return nil, e.create(run, request) },
	})
}

type preparedGame struct {
	base   string
	loader launcher.Manifest
}

func (e *Engine) create(run taskRun, request CreateRequest) error {
	run.report("Resolving Minecraft version")
	plan, err := e.catalog.PlanCreate(run.ctx, e.workspace, gameinstall.Request(request))
	if err != nil {
		return err
	}
	game, err := e.prepareGame(run, plan)
	if err != nil {
		return err
	}
	run.report("Checking and saving game")
	return e.catalog.PublishCreate(run.ctx, plan, game.base, game.loader, run.commit)
}

func (e *Engine) prepareGame(run taskRun, plan gameinstall.CreatePlan) (preparedGame, error) {
	base := func(parent taskRun) (string, error) {
		// The engine fixes the workspace. The manifest digest identifies the
		// verified set of artifacts within that workspace.
		return require(parent, "Prepare Minecraft files", "minecraft-base:"+plan.BaseKey(), func(task taskRun) (string, error) {
			task.report("Preparing Minecraft files")
			return e.catalog.PrepareBase(task.ctx, plan)
		})
	}
	if plan.HasLoader() {
		return require(run, "Prepare mod loader", "", func(task taskRun) (preparedGame, error) {
			jar, err := base(task)
			if err != nil {
				return preparedGame{}, err
			}
			task.report("Preparing mod loader")
			loader, err := e.catalog.PrepareLoader(task.ctx, plan, jar)
			return preparedGame{jar, loader}, err
		})
	}
	jar, err := base(run)
	return preparedGame{base: jar}, err
}
