package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func newToggleModCommand(enabled bool) *cobra.Command {
	action, changed, unchanged := "disable", "Disabled", "Already disabled"
	if enabled {
		action, changed, unchanged = "enable", "Enabled", "Already enabled"
	}
	var game string
	cmd := &cobra.Command{
		Use: action + " <mod-id-or-file>", Short: action + " a local mod JAR",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentEngine()
			if err != nil {
				return err
			}
			defer workspace.Close()
			result, err := workspace.SetModEnabled(cmd.Context(), game, args[0], enabled)
			if err != nil {
				return err
			}
			if !result.Changed {
				return printModChange(cmd, unchanged, result)
			}
			return printModChange(cmd, changed, result)
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

func newInstallModCommand() *cobra.Command {
	var game string
	cmd := &cobra.Command{
		Use: "install <jar>", Short: "Install a mod from a local JAR",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentEngine()
			if err != nil {
				return err
			}
			defer workspace.Close()
			result, err := workspace.InstallMod(cmd.Context(), game, args[0])
			if err != nil {
				return err
			}
			return printModChange(cmd, "Installed", result)
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

func printModChange(cmd *cobra.Command, message string, result engine.ModChange) error {
	scope := ""
	if result.Shared {
		scope = " (shared directory)"
	}
	_, err := fmt.Fprintln(cmd.OutOrStdout(), message, terminalCell(result.Path)+scope)
	return err
}
