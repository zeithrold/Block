package engine

import (
	"context"
	"errors"
	"slices"

	"github.com/zeithrold/block/internal/launcher"
)

type Diagnostic = launcher.Diagnostic

type DiagnosticTask struct{ TaskHandle }

// WaitReport returns the findings even when a check in the report failed.
func (t DiagnosticTask) WaitReport(ctx context.Context) ([]Diagnostic, error) {
	if err := t.Wait(ctx); err != nil {
		return nil, err
	}
	report, ok := taskResult[[]Diagnostic](t.TaskHandle)
	if !ok {
		return nil, errors.New("diagnostic task finished without a report")
	}
	return slices.Clone(report), nil
}

func (e *Engine) StartDoctor(ctx context.Context, request LaunchRequest) (DiagnosticTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Diagnose game",
		work: func(run taskRun) (any, error) {
			run.report("Checking launch requirements")
			return e.workspace.Doctor(run.ctx, request.Version, request.Java, request.Account)
		},
	})
	return DiagnosticTask{task}, err
}

func (e *Engine) StartModCheck(ctx context.Context, version string) (DiagnosticTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Check mods",
		work: func(run taskRun) (any, error) {
			run.report("Checking installed mods")
			return e.workspace.CheckMods(run.ctx, version)
		},
	})
	return DiagnosticTask{task}, err
}
