package cli

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
)

var ErrCheckFailed = errors.New("diagnostic checks failed")

func newDoctorCommand() *cobra.Command {
	var java, account string
	cmd := &cobra.Command{
		Use: "doctor <game>", Short: "Diagnose local problems that can affect a game launch",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentWorkspace()
			if err != nil {
				return err
			}
			report, err := workspace.Doctor(cmd.Context(), args[0], java, account)
			if err != nil {
				return err
			}
			return printDiagnostics(cmd, report)
		},
	}
	cmd.Flags().StringVar(&java, "java", "", "Check a registered Java runtime by name")
	cmd.Flags().StringVar(&account, "account", "", "Check a saved account by name or ID")
	return cmd
}

func newCheckModsCommand() *cobra.Command {
	var game string
	cmd := &cobra.Command{
		Use: "check", Short: "Check installed mods and locally declared dependencies",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			workspace, err := currentWorkspace()
			if err != nil {
				return err
			}
			report, err := workspace.CheckMods(cmd.Context(), game)
			if err != nil {
				return err
			}
			if len(report) == 0 {
				report = []launcher.Diagnostic{{Check: "Mods", State: "OK"}}
			}
			return printDiagnostics(cmd, report)
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

func printDiagnostics(cmd *cobra.Command, report []launcher.Diagnostic) error {
	rows := make([][]string, 0, len(report))
	var failed bool
	for _, check := range report {
		status := check.State
		if check.Reason != "" {
			status += " (" + check.Reason + ")"
		}
		rows = append(rows, []string{check.Check, status})
		failed = failed || check.State == "Error"
	}
	if err := printTable(cmd.OutOrStdout(), []string{"CHECK", "STATUS"}, rows); err != nil {
		return err
	}
	if failed {
		return ErrCheckFailed
	}
	return nil
}
