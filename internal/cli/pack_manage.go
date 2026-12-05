package cli

import (
	"errors"
	"fmt"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func newResourcePackCommand(action string) *cobra.Command {
	var game, before, after string
	var top, bottom bool
	help := map[string]string{
		"enable":  "Enable a local resource pack at the highest priority",
		"disable": "Disable a local resource pack",
		"move":    "Change the priority of an enabled resource pack",
	}
	cmd := &cobra.Command{
		Use: action + " <pack>", Short: help[action],
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentEngine()
			if err != nil {
				return err
			}
			defer workspace.Close()
			change := engine.ResourcePackChange{Action: action, Pack: args[0]}
			switch {
			case before != "":
				change.Position, change.Reference = "before", before
			case after != "":
				change.Position, change.Reference = "after", after
			case top:
				change.Position = "top"
			case bottom:
				change.Position = "bottom"
			}
			result, err := workspace.ChangeResourcePack(cmd.Context(), game, change)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s %q in %s.\n", result.State, terminalCell(result.Name), packChangeDirectory(result))
			return err
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	if action == "move" {
		cmd.Flags().StringVar(&before, "before", "", "Give this pack higher priority than the specified pack")
		cmd.Flags().StringVar(&after, "after", "", "Give this pack lower priority than the specified pack")
		cmd.Flags().BoolVar(&top, "top", false, "Move to the highest priority")
		cmd.Flags().BoolVar(&bottom, "bottom", false, "Move to the lowest priority")
		cmd.MarkFlagsMutuallyExclusive("before", "after", "top", "bottom")
		cmd.MarkFlagsOneRequired("before", "after", "top", "bottom")
	}
	return cmd
}

func newShaderPackCommand(action string) *cobra.Command {
	var game, renderer string
	help := map[string]string{
		"select": "Select a local shader pack",
		"on":     "Turn shaders on with the selected pack",
		"off":    "Turn shaders off and keep the selected pack",
	}
	cmd := &cobra.Command{
		Use: action, Short: help[action], Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			workspace, err := currentEngine()
			if err != nil {
				return err
			}
			defer workspace.Close()
			change := engine.ShaderPackChange{Action: action, Renderer: renderer}
			if action == "select" {
				if len(args) > 0 {
					change.Pack = args[0]
				} else {
					change.Pack, err = pickShaderPack(cmd, workspace, game)
					if errors.Is(err, huh.ErrUserAborted) {
						return nil
					}
					if err != nil {
						return err
					}
				}
			}
			result, err := workspace.ChangeShaderPack(cmd.Context(), game, change)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Shaders: %s\n", result.State); err != nil {
				return err
			}
			if result.Name != "" {
				if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Selected: %s\n", terminalCell(result.Name)); err != nil {
					return err
				}
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Game directory: %s\n", packChangeDirectory(result))
			return err
		},
	}
	if action == "select" {
		cmd.Use += " [pack]"
		cmd.Args = cobra.MaximumNArgs(1)
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	cmd.Flags().StringVar(&renderer, "renderer", "", "Use Iris, Oculus, or OptiFine (iris, oculus, or optifine)")
	return cmd
}

func pickShaderPack(cmd *cobra.Command, workspace *engine.Engine, game string) (string, error) {
	if !interactive(cmd) {
		return "", errors.New("specify a shader pack name or run select in an interactive terminal")
	}
	list, err := workspace.ListContent(game, engine.ShaderPacks)
	if err != nil {
		return "", err
	}
	if len(list.Entries) == 0 {
		return "", errors.New("no shader packs found")
	}
	var options []huh.Option[string]
	var picked string
	for _, entry := range list.Entries {
		label := terminalCell(entry.Name)
		if entry.Directory {
			label += "/"
		}
		if entry.ShaderPack.Selected == "Yes" {
			picked = entry.Name
		}
		options = append(options, huh.NewOption(label, entry.Name).Selected(entry.ShaderPack.Selected == "Yes"))
	}
	field := huh.NewSelect[string]().Title("Shader pack").Options(options...).Value(&picked).
		Filtering(true).Description("Type a pack name to search")
	if err := runGameField(cmd, field); err != nil {
		return "", err
	}
	return picked, nil
}

func packChangeDirectory(result engine.PackChange) string {
	directory := terminalCell(result.Directory)
	if result.Shared {
		directory += " (shared directory)"
	}
	return directory
}
