package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func newGameCreateCommand() *cobra.Command {
	var request engine.CreateRequest
	var prompt bool
	cmd := &cobra.Command{
		Use: "create", Short: "Install a named Minecraft version with an optional loader and OptiFine",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			directory, err := currentDirectory()
			if err != nil {
				return err
			}
			launcher := engine.New(directory)
			defer launcher.Close()
			spec := request
			if prompt || spec.Version == "" || spec.Name == "" {
				if !interactive(cmd) {
					return errors.New("provide --version and --name, or run game create in an interactive terminal")
				}
				if err := fillGameRequest(cmd, launcher, &spec); err != nil {
					return err
				}
			}
			message := fmt.Sprintf("Creating %s…", terminalCell(spec.Name))
			if err := withTaskProgress(cmd, launcher, message, func(ctx context.Context) (engine.TaskHandle, error) {
				return launcher.StartCreate(ctx, spec)
			}, nil); err != nil {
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

func fillGameRequest(cmd *cobra.Command, launcher *engine.Engine, spec *engine.CreateRequest) error {
	if spec.Version == "" {
		var releases []string
		if err := withProgress(cmd, "Loading Minecraft versions", func(ctx context.Context) error {
			var err error
			releases, err = launcher.Versions(ctx)
			return err
		}); err != nil {
			return err
		}
		choices := make([]huh.Option[string], 0, len(releases))
		for _, release := range releases {
			choices = append(choices, huh.NewOption(terminalCell(release), release))
		}
		if err := chooseVersion(cmd, "Minecraft version", &spec.Version, choices); err != nil {
			return err
		}
	}
	if spec.ModLoader == "" {
		if err := chooseLoader(cmd, launcher, spec); err != nil {
			return err
		}
	}
	optifine, err := engine.SupportsOptiFine(spec.ModLoader)
	if err != nil {
		return err
	}
	if spec.OptiFine == "" && spec.OptiFineJar == "" && optifine {
		if err := chooseOptiFine(cmd, launcher, spec); err != nil {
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
			if !engine.ValidGameName(value) {
				return errors.New("enter a valid local version name")
			}
			return nil
		})
		return runGameField(cmd, name)
	}
	return nil
}

func chooseLoader(cmd *cobra.Command, launcher *engine.Engine, spec *engine.CreateRequest) error {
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
		versions, err = launcher.LoaderVersions(ctx, kind, spec.Version)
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

func chooseOptiFine(cmd *cobra.Command, launcher *engine.Engine, spec *engine.CreateRequest) error {
	enable := huh.NewSelect[string]().Title("OptiFine").Options(
		huh.NewOption("Off", "off"),
		huh.NewOption("Import an official OptiFine JAR", "import"),
	).Value(&spec.OptiFine)
	if err := runGameField(cmd, enable); err != nil || spec.OptiFine == "off" {
		return err
	}
	var versions []string
	if err := withProgress(cmd, "Loading OptiFine builds", func(ctx context.Context) error {
		var err error
		versions, err = launcher.OptiFineVersions(ctx, spec.Version, spec.ModLoader)
		return err
	}); err != nil {
		return err
	}
	choices := make([]huh.Option[string], 0, len(versions)+1)
	choices = append(choices, huh.NewOption("Off", "off"))
	for _, version := range versions {
		choices = append(choices, huh.NewOption(strings.ReplaceAll(version, "_", " "), version))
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
