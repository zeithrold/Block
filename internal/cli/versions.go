package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newVersionsCommand() *cobra.Command {
	versions := &cobra.Command{Use: "versions", Short: "Find installed Minecraft versions"}
	versions.AddCommand(&cobra.Command{
		Use: "list", Short: "List the versions in .minecraft/versions",
		Args: cobra.NoArgs,
		RunE: listVersions,
	})
	return versions
}

func listVersions(cmd *cobra.Command, _ []string) error {
	workspace, err := currentEngine()
	if err != nil {
		return err
	}
	defer workspace.Close()
	versions, err := workspace.InstalledVersions()
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No Minecraft versions found in .minecraft/versions.")
		return err
	}
	rows := make([][]string, 0, len(versions))
	for _, version := range versions {
		status := "Discovered"
		if version.Problem != nil {
			status = "Invalid metadata"
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "%s: %s\n", version.ID, terminalCell(version.Problem.Error())); err != nil {
				return err
			}
		}
		rows = append(rows, []string{version.ID, version.Type, status})
	}
	return printTable(cmd.OutOrStdout(), []string{"VERSION", "TYPE", "STATUS"}, rows)
}
