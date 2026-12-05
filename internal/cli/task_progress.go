package cli

import (
	"context"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func withTaskProgress(cmd *cobra.Command, launcher *engine.Engine, message string, start func(context.Context) (engine.TaskHandle, error), handleInput func(engine.InputRequestID) error) error {
	ctx := cmd.Context()
	if !interactive(cmd) {
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), message); err != nil {
			return err
		}
		task, err := start(ctx)
		if err != nil {
			return err
		}
		return task.Wait(context.WithoutCancel(ctx))
	}

	task, err := start(ctx)
	if err != nil {
		return err
	}
	for {
		viewErr := observeTask(cmd, launcher, task, message, handleInput != nil)
		snapshot := task.Snapshot()
		if snapshot.State.Done() {
			return task.Wait(context.WithoutCancel(ctx))
		}
		if viewErr == nil && handleInput != nil && snapshot.InputID != 0 {
			viewErr = handleInput(snapshot.InputID)
			if viewErr == nil {
				continue
			}
		}

		task.Cancel()
		result := task.Wait(context.WithoutCancel(ctx))
		if ctx.Err() != nil || errors.Is(viewErr, context.Canceled) || errors.Is(viewErr, context.DeadlineExceeded) {
			return result
		}
		if errors.Is(result, context.Canceled) && viewErr != nil {
			return viewErr
		}
		return errors.Join(viewErr, result)
	}
}

func observeTask(cmd *cobra.Command, launcher *engine.Engine, task engine.TaskHandle, message string, pauseForInput bool) error {
	sub := launcher.Subscribe()
	defer sub.Close()
	viewCtx, stopView := context.WithCancel(cmd.Context())
	defer stopView()
	return runProgress(cmd, viewCtx, message, task.Wait, func() tea.Msg {
		if _, err := sub.Next(viewCtx); err != nil {
			return nil
		}
		snapshot := task.Snapshot()
		if snapshot.State.Done() {
			return nil
		}
		if pauseForInput && snapshot.InputID != 0 {
			return progressResult{}
		}
		stage := taskStage(launcher, snapshot)
		if stage == "" {
			return progressMessage(message)
		}
		return progressMessage(message + " " + stage)
	})
}

func taskStage(launcher *engine.Engine, task engine.TaskSnapshot) string {
	stage := task.Stage
	for task.WaitingOn != 0 {
		dependency, ok := launcher.Task(task.WaitingOn)
		if !ok {
			break
		}
		if dependency.Stage != "" && !dependency.State.Done() {
			stage = dependency.Stage
		}
		task = dependency
	}
	return stage
}
