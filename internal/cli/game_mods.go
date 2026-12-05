package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
)

func printModList(w io.Writer, list launcher.ContentList, details bool) error {
	if list.ModLoader != "" {
		if _, err := fmt.Fprintf(w, "Loader: %s\n\n", terminalCell(list.ModLoader)); err != nil {
			return err
		}
	}
	headers := []string{"MOD", "VERSION", "STATUS"}
	if details {
		headers = []string{"MOD", "ID", "VERSION", "STATUS", "FILE"}
	}
	rows := make([][]string, 0, len(list.Entries))
	for _, entry := range list.Entries {
		mod := entry.Mod
		row := []string{mod.Name, modField(mod.Version), mod.Status}
		if details {
			row = []string{mod.Name, modField(mod.ID), modField(mod.Version), mod.Status, entry.Name}
		}
		rows = append(rows, row)
	}
	return printTable(w, headers, rows)
}

func newShowModCommand() *cobra.Command {
	var game string
	cmd := &cobra.Command{
		Use: "show <mod-id-or-file>", Short: "Show local metadata and declared dependencies for a mod",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentWorkspace()
			if err != nil {
				return err
			}
			list, err := workspace.ListContent(game, launcher.Mods)
			if err != nil {
				return err
			}
			return showMod(cmd.OutOrStdout(), list.Entries, args[0])
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

func showMod(w io.Writer, mods []launcher.ContentEntry, query string) error {
	var byFile, byID []launcher.ContentEntry
	for _, entry := range mods {
		if entry.Name == query {
			byFile = append(byFile, entry)
		}
		if entry.Mod.ID == query {
			byID = append(byID, entry)
		}
	}
	selected := byFile
	if len(selected) == 0 {
		if len(byID) > 1 {
			files := make([]string, 0, len(byID))
			for _, entry := range byID {
				files = append(files, fmt.Sprintf("%q", entry.Name))
			}
			return fmt.Errorf("multiple JARs contain mod %q. Use a filename: %s", query, strings.Join(files, ", "))
		}
		selected = byID
	}
	if len(selected) == 0 {
		return fmt.Errorf("no mod found for %q", query)
	}
	for i, entry := range selected {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if err := printModDetails(w, entry); err != nil {
			return err
		}
	}
	return nil
}

func printModDetails(w io.Writer, entry launcher.ContentEntry) error {
	mod := entry.Mod
	title := mod.Name
	if mod.Version != "" {
		title += " " + mod.Version
	}
	if _, err := fmt.Fprintf(w, "%s\n\n", terminalCell(title)); err != nil {
		return err
	}
	rows := [][]string{
		{"ID", modField(mod.ID)},
		{"Metadata", modField(mod.Metadata)},
		{"Status", mod.Status},
		{"File", filepath.Join("mods", entry.Name)},
	}
	if err := printTable(w, []string{"FIELD", "VALUE"}, rows); err != nil {
		return err
	}
	if description := strings.TrimSpace(mod.Description); description != "" {
		if _, err := fmt.Fprintf(w, "\nDescription\n%s\n", terminalCell(description)); err != nil {
			return err
		}
	}
	if len(mod.Requirements) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(w, "\nRequired dependencies"); err != nil {
		return err
	}
	deps := make([][]string, 0, len(mod.Requirements))
	for _, dep := range mod.Requirements {
		deps = append(deps, []string{dep.ID, modField(dep.Constraint)})
	}
	return printTable(w, []string{"ID", "CONSTRAINT"}, deps)
}

func modField(value string) string {
	if value == "" {
		return "—"
	}
	return value
}
