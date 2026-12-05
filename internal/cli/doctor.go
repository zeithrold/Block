package cli

import (
	"context"
	"errors"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

var ErrCheckFailed = errors.New("diagnostic checks failed")

func newDoctorCommand() *cobra.Command {
	var java, account string
	cmd := &cobra.Command{
		Use: "doctor <game>", Short: "Diagnose local problems that can affect a game launch",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			directory, err := currentDirectory()
			if err != nil {
				return err
			}
			launcher := engine.New(directory)
			defer launcher.Close()
			task, err := launcher.StartDoctor(cmd.Context(), engine.LaunchRequest{Version: args[0], Java: java, Account: account})
			if err != nil {
				return err
			}
			report, err := task.WaitReport(context.WithoutCancel(cmd.Context()))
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
			directory, err := currentDirectory()
			if err != nil {
				return err
			}
			launcher := engine.New(directory)
			defer launcher.Close()
			task, err := launcher.StartModCheck(cmd.Context(), game)
			if err != nil {
				return err
			}
			report, err := task.WaitReport(context.WithoutCancel(cmd.Context()))
			if err != nil {
				return err
			}
			if len(report) == 0 {
				report = []engine.Diagnostic{{Check: "Mods", State: "OK"}}
			}
			return printDiagnostics(cmd, report)
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

func printDiagnostics(cmd *cobra.Command, report []engine.Diagnostic) error {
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
