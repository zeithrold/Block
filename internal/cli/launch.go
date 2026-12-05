package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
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

func currentWorkspace() (launcher.Workspace, error) {
	cwd, err := currentDirectory()
	if err != nil {
		return launcher.Workspace{}, err
	}
	return launcher.NewWorkspace(cwd), nil
}

func currentDirectory() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("find current working directory: %w", err)
	}
	return cwd, nil
}

func launchVersion(cmd *cobra.Command, id string, options launchOptions) error {
	ctx := cmd.Context()
	workspace, err := currentWorkspace()
	if err != nil {
		return err
	}
	plan, err := workspace.Plan(ctx, id, options.java)
	if err != nil {
		return err
	}
	if options.dryRun {
		if err := printTable(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, [][]string{
			{"Version", plan.Version},
			{"Java", fmt.Sprintf("%s (Java %s, %s)", plan.Java.Name, plan.Java.Version, plan.Java.Arch)},
			{"Java executable", plan.Java.Executable},
			{"Data mode", plan.DataMode()},
			{"Game directory", plan.GameDir},
		}); err != nil {
			return err
		}
		return plan.Validate()
	}
	return plan.Run(ctx, options.account, cmd.OutOrStdout(), cmd.ErrOrStderr(), func(player string) error {
		_, err := fmt.Fprintf(cmd.ErrOrStderr(), "Launching Minecraft %s as %s.\n", plan.Version, player)
		return err
	})
}
