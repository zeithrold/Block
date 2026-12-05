package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

type launchOptions struct {
	java, account string
	dryRun        bool
}

func newLaunchCommand() *cobra.Command {
	var options launchOptions
	cmd := &cobra.Command{
		Use: "launch <version>", Short: "Launch an installed Minecraft version",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return launchVersion(cmd, args[0], options)
		},
	}
	cmd.Flags().StringVar(&options.java, "java", "", "Use a registered Java runtime by name")
	cmd.Flags().StringVar(&options.account, "account", "", "Use a saved account by name or ID")
	cmd.Flags().BoolVar(&options.dryRun, "dry-run", false, "Show the launch plan and check local files")
	return cmd
}

func launchVersion(cmd *cobra.Command, id string, options launchOptions) error {
	ctx := cmd.Context()
	directory, err := currentDirectory()
	if err != nil {
		return err
	}
	launcher := engine.New(directory)
	defer launcher.Close()
	request := engine.LaunchRequest{Version: id, Java: options.java, Account: options.account}
	if options.dryRun {
		preview, err := launcher.InspectLaunch(ctx, request)
		if preview == nil {
			return err
		}
		if err := printTable(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, [][]string{
			{"Version", preview.Version},
			{"Java", fmt.Sprintf("%s (Java %s, %s)", preview.JavaName, preview.JavaVersion, preview.JavaArch)},
			{"Java executable", preview.JavaExecutable},
			{"Data mode", preview.DataMode},
			{"Game directory", preview.GameDirectory},
		}); err != nil {
			return err
		}
		return err
	}
	task, err := launcher.StartLaunch(ctx, request, engine.LaunchOutput{
		Stdout: cmd.OutOrStdout(), Stderr: cmd.ErrOrStderr(),
		Starting: func(start engine.LaunchStart) error {
			_, err := fmt.Fprintf(cmd.ErrOrStderr(), "Launching Minecraft %s as %s.\n", start.Version, start.Player)
			return err
		},
	})
	if err != nil {
		return err
	}
	return task.Wait(context.WithoutCancel(ctx))
}
