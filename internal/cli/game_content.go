package cli

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/launcher"
)

func newGameContentCommand(kind launcher.ContentKind, label string) *cobra.Command {
	group := &cobra.Command{Use: string(kind), Short: "Inspect local " + label}
	var game string
	var details bool
	list := &cobra.Command{
		Use: "list", Short: "List local " + label,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return listGameContent(cmd, game, kind, label, details)
		},
	}
	list.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	switch kind {
	case launcher.Mods:
		list.Flags().BoolVar(&details, "details", false, "Include Mod IDs and JAR filenames")
		group.AddCommand(newShowModCommand(), newToggleModCommand(true), newToggleModCommand(false), newInstallModCommand(), newCheckModsCommand(), newContentEditCommand(kind))
	case launcher.ResourcePacks:
		group.AddCommand(newResourcePackCommand("enable"), newResourcePackCommand("disable"), newResourcePackCommand("move"), newContentEditCommand(kind))
	case launcher.ShaderPacks:
		group.AddCommand(newShaderPackCommand("select"), newShaderPackCommand("on"), newShaderPackCommand("off"))
	}
	group.AddCommand(list)
	return group
}

func listGameContent(cmd *cobra.Command, id string, kind launcher.ContentKind, label string, details bool) error {
	workspace, err := currentWorkspace()
	if err != nil {
		return err
	}
	list, err := workspace.ListContent(id, kind)
	if err != nil {
		return err
	}
	if kind == launcher.ShaderPacks {
		state := list.ShaderSwitch
		if state == "" {
			state = "Unknown"
		}
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Shaders: %s\n\n", state); err != nil {
			return err
		}
	}
	entries := list.Entries
	if len(entries) == 0 {
		if id == "" {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "No %s found.\n", label)
			return err
		}
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "No %s found for %q.\n", label, id)
		return err
	}
	if kind == launcher.Mods {
		return printModList(cmd.OutOrStdout(), list, details)
	}

	headers := []string{"NAME"}
	var shaderRequirements, shaderDescription bool
	switch kind {
	case launcher.ResourcePacks:
		headers = append(headers, "SELECTED", "PRIORITY", "COMPATIBILITY", "DESCRIPTION")
	case launcher.ShaderPacks:
		headers = append(headers, "SELECTED")
		shaderRequirements = slices.ContainsFunc(entries, func(entry launcher.ContentEntry) bool { return entry.ShaderPack.Requirements != "" })
		shaderDescription = slices.ContainsFunc(entries, func(entry launcher.ContentEntry) bool { return entry.ShaderPack.Description != "" })
		if shaderRequirements {
			headers = append(headers, "REQUIRES")
		}
		if shaderDescription {
			headers = append(headers, "DESCRIPTION")
		}
	}
	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name
		if entry.Directory {
			name += "/"
		}
		row := []string{name}
		switch kind {
		case launcher.ResourcePacks:
			pack := entry.ResourcePack
			priority := "—"
			if pack.Priority > 0 {
				priority = strconv.Itoa(pack.Priority)
			}
			row = append(row, pack.Selected, priority, pack.Compatibility, pack.Description)
		case launcher.ShaderPacks:
			pack := entry.ShaderPack
			row = append(row, pack.Selected)
			if shaderRequirements {
				row = append(row, pack.Requirements)
			}
			if shaderDescription {
				row = append(row, pack.Description)
			}
		}
		rows = append(rows, row)
	}
	return printTable(cmd.OutOrStdout(), headers, rows)
}
