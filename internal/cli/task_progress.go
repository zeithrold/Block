package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func withTaskProgress(cmd *cobra.Command, launcher *engine.Engine, message string, start func(context.Context) (engine.TaskHandle, error), handleInput func(engine.InputRequestID) error) error {
	ctx := cmd.Context()
	terminal := interactive(cmd)
	if !terminal && message != "" {
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), message); err != nil {
			return err
		}
	}

	task, err := start(ctx)
	if err != nil {
		return err
	}
	if !terminal {
		if handleInput == nil && message != "" {
			return task.Wait(context.WithoutCancel(ctx))
		}
		var progress io.Writer
		if message == "" {
			progress = cmd.ErrOrStderr()
		}
		return waitForTask(ctx, launcher, task, progress, handleInput)
	}
	for {
		viewErr := observeTask(cmd, launcher, task, message, handleInput != nil)
		snapshot := task.Snapshot()
		if snapshot.State.Done() {
			return task.Wait(context.WithoutCancel(ctx))
		}
		if viewErr == nil && handleInput != nil {
			if snapshot.InputID == 0 {
				continue
			}
			viewErr = handleInput(snapshot.InputID)
			if viewErr == nil || inputExpired(task, snapshot.InputID, viewErr) {
				continue
			}
		}

		return stopTask(ctx, task, viewErr)
	}
}

func waitForTask(ctx context.Context, launcher *engine.Engine, task engine.TaskHandle, progress io.Writer, handleInput func(engine.InputRequestID) error) error {
	sub := launcher.Subscribe()
	defer sub.Close()
	var stage string
	for {
		snapshot := task.Snapshot()
		if progress != nil && snapshot.Stage != "" && snapshot.Stage != stage {
			stage = snapshot.Stage
			if _, err := fmt.Fprintln(progress, stage); err != nil {
				return stopTask(ctx, task, err)
			}
		}
		if snapshot.State.Done() {
			return task.Wait(context.WithoutCancel(ctx))
		}
		if snapshot.InputID != 0 {
			if handleInput == nil {
				return stopTask(ctx, task, errors.New("task requested input without a handler"))
			}
			if err := handleInput(snapshot.InputID); err != nil && !inputExpired(task, snapshot.InputID, err) {
				return stopTask(ctx, task, err)
			}
			continue
		}
		if _, err := sub.Next(ctx); err != nil {
			return stopTask(ctx, task, err)
		}
	}
}

func inputExpired(task engine.TaskHandle, id engine.InputRequestID, err error) bool {
	return errors.Is(err, engine.ErrInputNotPending) && task.Snapshot().InputID != id
}

func stopTask(ctx context.Context, task engine.TaskHandle, viewErr error) error {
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
		if message == "" || message == stage {
			return progressMessage(stage)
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
