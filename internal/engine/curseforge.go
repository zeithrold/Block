package engine

import (
	"context"
	"errors"
	"strings"

	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/curseforge"
)

type CurseForgeProject = curseforge.Project

func (e *Engine) SearchCurseForge(ctx context.Context, query string, limit int) ([]CurseForgeProject, error) {
	if strings.TrimSpace(query) == "" || limit < 1 || limit > 50 {
		return nil, errors.New("provide a nonempty query and a limit between 1 and 50")
	}
	client, err := curseforge.New(buildconfig.CurseForgeAPIKey)
	if err != nil {
		return nil, err
	}
	return client.Search(ctx, query, limit)
}

func (e *Engine) StartCurseForgeDownload(ctx context.Context, projectID, fileID int64, destination string) (TaskHandle, error) {
	if strings.TrimSpace(destination) == "" {
		return TaskHandle{}, errors.New("provide a destination file")
	}
	if projectID <= 0 || fileID <= 0 {
		return TaskHandle{}, errors.New("project ID and file ID must be positive integers")
	}
	client, err := curseforge.New(buildconfig.CurseForgeAPIKey)
	if err != nil {
		return TaskHandle{}, err
	}
	return e.tasks.start(ctx, taskSpec{
		name: "Download CurseForge file",
		work: func(run taskRun) (any, error) {
			run.report("Downloading CurseForge file")
			return nil, client.DownloadWithCommit(run.ctx, projectID, fileID, destination, run.commit)
		},
	})
}
