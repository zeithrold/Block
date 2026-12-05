package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/gameinstall"
	"github.com/zeithrold/block/internal/launcher"
)

func newGameCommand() *cobra.Command {
	game := &cobra.Command{Use: "game", Short: "Create, import, and inspect Minecraft games"}
	game.AddCommand(
		newGameCreateCommand(), newGameImportCommand(),
		newGameContentCommand(launcher.Mods, "mods"),
		newGameContentCommand(launcher.ResourcePacks, "resource packs"),
		newGameContentCommand(launcher.ShaderPacks, "shader packs"),
	)
	return game
}

func newGameCreateCommand() *cobra.Command {
	var request gameinstall.Request
	var prompt bool
	cmd := &cobra.Command{
		Use: "create", Short: "Install a named Minecraft version with an optional loader and OptiFine",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			workspace, err := currentWorkspace()
			if err != nil {
				return err
			}
			catalog := gameinstall.NewCatalog()
			spec := request
			if prompt || spec.Version == "" || spec.Name == "" {
				if !interactive(cmd) {
					return errors.New("provide --version and --name, or run game create in an interactive terminal")
				}
				if err := fillGameRequest(cmd, catalog, &spec); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Creating %s…\n", terminalCell(spec.Name)); err != nil {
				return err
			}
			if err := catalog.Create(cmd.Context(), workspace, spec); err != nil {
				return err
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Created %s.", terminalCell(spec.Name)))
		},
	}
	cmd.Flags().StringVar(&request.Version, "version", "", "Minecraft version")
	cmd.Flags().StringVar(&request.ModLoader, "modloader", "", "none, fabric-<version>, forge-<version>, or neoforge-<version>")
	cmd.Flags().StringVar(&request.Name, "name", "", "Local version name")
	cmd.Flags().StringVar(&request.OptiFine, "optifine", "", "OptiFine build (for example I6) or off")
	cmd.Flags().StringVar(&request.OptiFineJar, "optifine-jar", "", "Path to the official OptiFine installer JAR")
	cmd.Flags().BoolVar(&prompt, "interactive", false, "Prompt for options omitted from the command line")
	return cmd
}

func fillGameRequest(cmd *cobra.Command, catalog gameinstall.Catalog, spec *gameinstall.Request) error {
	if spec.Version == "" {
		var releases []gameinstall.Release
		if err := withProgress(cmd, "Loading Minecraft versions", func(ctx context.Context) error {
			var err error
			releases, err = catalog.Versions(ctx)
			return err
		}); err != nil {
			return err
		}
		choices := make([]huh.Option[string], 0, len(releases))
		for _, release := range releases {
			if !launcher.ValidVersionID(release.ID) {
				continue
			}
			choices = append(choices, huh.NewOption(terminalCell(release.ID), release.ID))
		}
		if err := chooseVersion(cmd, "Minecraft version", &spec.Version, choices); err != nil {
			return err
		}
	}
	if spec.ModLoader == "" {
		if err := chooseLoader(cmd, catalog, spec); err != nil {
			return err
		}
	}
	loader, err := gameinstall.ParseLoader(spec.ModLoader)
	if err != nil {
		return err
	}
	if spec.OptiFine == "" && spec.OptiFineJar == "" && (loader.Kind == "none" || loader.Kind == "forge") {
		if err := chooseOptiFine(cmd, catalog, loader, spec); err != nil {
			return err
		}
	}
	if spec.OptiFine != "" && spec.OptiFine != "off" && spec.OptiFineJar == "" {
		jar := huh.NewInput().Title("OptiFine installer JAR").Description("Path to the JAR from optifine.net").
			Value(&spec.OptiFineJar).Validate(func(path string) error {
			if strings.TrimSpace(path) == "" {
				return errors.New("enter the path to the official OptiFine JAR")
			}
			return nil
		})
		if err := runGameField(cmd, jar); err != nil {
			return err
		}
	}
	if spec.Name == "" {
		name := huh.NewInput().Title("Version name").Value(&spec.Name).Validate(func(value string) error {
			if !launcher.ValidVersionID(value) {
				return errors.New("enter a valid local version name")
			}
			return nil
		})
		return runGameField(cmd, name)
	}
	return nil
}

func chooseLoader(cmd *cobra.Command, catalog gameinstall.Catalog, spec *gameinstall.Request) error {
	kind := "none"
	field := huh.NewSelect[string]().Title("Mod loader").Options(
		huh.NewOption("None", "none"), huh.NewOption("Fabric", "fabric"),
		huh.NewOption("Forge", "forge"), huh.NewOption("NeoForge", "neoforge"),
	).Value(&kind)
	if err := runGameField(cmd, field); err != nil {
		return err
	}
	if kind == "none" {
		spec.ModLoader = kind
		return nil
	}
	var versions []string
	if err := withProgress(cmd, "Loading mod loader versions", func(ctx context.Context) error {
		var err error
		versions, err = catalog.LoaderVersions(ctx, kind, spec.Version)
		return err
	}); err != nil {
		return err
	}
	choices := make([]huh.Option[string], 0, len(versions))
	for _, version := range versions {
		choices = append(choices, huh.NewOption(terminalCell(version), kind+"-"+version))
	}
	return chooseVersion(cmd, "Mod loader version for "+terminalCell(spec.Version), &spec.ModLoader, choices)
}

func chooseOptiFine(cmd *cobra.Command, catalog gameinstall.Catalog, loader gameinstall.Loader, spec *gameinstall.Request) error {
	enable := huh.NewSelect[string]().Title("OptiFine").Options(
		huh.NewOption("Off", "off"),
		huh.NewOption("Import an official OptiFine JAR", "import"),
	).Value(&spec.OptiFine)
	if err := runGameField(cmd, enable); err != nil || spec.OptiFine == "off" {
		return err
	}
	var versions []gameinstall.OptiFineRelease
	if err := withProgress(cmd, "Loading OptiFine builds", func(ctx context.Context) error {
		var err error
		versions, err = catalog.OptiFineVersions(ctx, spec.Version, loader)
		return err
	}); err != nil {
		return err
	}
	choices := make([]huh.Option[string], 0, len(versions)+1)
	choices = append(choices, huh.NewOption("Off", "off"))
	for _, version := range versions {
		choices = append(choices, huh.NewOption(strings.ReplaceAll(version.Build, "_", " "), version.Build))
	}
	spec.OptiFine = ""
	return chooseVersion(cmd, "OptiFine build for "+terminalCell(spec.Version), &spec.OptiFine, choices)
}

func chooseVersion(cmd *cobra.Command, title string, value *string, choices []huh.Option[string]) error {
	if len(choices) == 0 {
		return fmt.Errorf("no options available for %s", strings.ToLower(title))
	}
	field := huh.NewSelect[string]().Title(title).Options(choices...).Value(value).
		Filtering(true).Description("Type a version to search")
	return runGameField(cmd, field)
}

func runGameField(cmd *cobra.Command, field huh.Field) error {
	return huh.NewForm(huh.NewGroup(field)).WithInput(cmd.InOrStdin()).
		WithOutput(cmd.ErrOrStderr()).RunWithContext(cmd.Context())
}
