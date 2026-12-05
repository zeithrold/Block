package engine

import (
	"context"
	"io"

	"github.com/zeithrold/block/internal/launcher"
)

type LaunchRequest struct {
	Version, Java, Account string
}

type LaunchPreview struct {
	Version, GameDirectory, DataMode                string
	JavaName, JavaVersion, JavaArch, JavaExecutable string
}

type LaunchStart struct {
	Version, Player string
}

// LaunchOutput describes the caller's destinations for game output. If set,
// Starting runs before the JVM starts and can abort the launch with an error.
type LaunchOutput struct {
	Stdout, Stderr io.Writer
	Starting       func(LaunchStart) error
}

type GameExit = launcher.GameExit

// InspectLaunch previews a launch and checks its local files. A preview can
// accompany a validation error when the launch was planned successfully.
func (e *Engine) InspectLaunch(ctx context.Context, request LaunchRequest) (*LaunchPreview, error) {
	plan, err := e.workspace.Plan(ctx, request.Version, request.Java)
	if err != nil {
		return nil, err
	}
	preview := &LaunchPreview{
		Version: plan.Version, GameDirectory: plan.GameDir, DataMode: plan.DataMode(),
		JavaName: plan.Java.Name, JavaVersion: plan.Java.Version, JavaArch: plan.Java.Arch, JavaExecutable: plan.Java.Executable,
	}
	return preview, plan.Validate()
}

// StartLaunch runs through game exit and cleanup. The JVM's output streams
// for the lifetime of the task, and cancelling the task stops the process.
func (e *Engine) StartLaunch(ctx context.Context, request LaunchRequest, output LaunchOutput) (TaskHandle, error) {
	return e.tasks.start(ctx, taskSpec{
		name: "Launch game",
		work: func(run taskRun) (any, error) { return nil, e.launch(run, request, output) },
	})
}

func (e *Engine) launch(run taskRun, request LaunchRequest, output LaunchOutput) error {
	plan, err := require(run, "Plan launch", "", func(dependency taskRun) (launcher.Plan, error) {
		dependency.report("Planning launch")
		return e.workspace.Plan(dependency.ctx, request.Version, request.Java)
	})
	if err != nil {
		return err
	}
	run.report("Preparing launch")
	return plan.Run(run.ctx, launcher.RunOptions{
		Account: request.Account, Stdout: output.Stdout, Stderr: output.Stderr,
		BeforeStart: func(player string) error {
			run.report("Starting Minecraft")
			if output.Starting != nil {
				return output.Starting(LaunchStart{Version: plan.Version, Player: player})
			}
			return nil
		},
		AfterStart: func() { run.report("Running Minecraft") },
	})
}
