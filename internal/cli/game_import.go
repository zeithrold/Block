package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/huh/v2"
	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

type importOptions struct {
	name, filesDir string
	dryRun         bool
}

func newGameImportCommand() *cobra.Command {
	var options importOptions
	cmd := &cobra.Command{
		Use: "import <archive>", Short: "Import a CurseForge or Modrinth modpack", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return importGame(cmd, args[0], options)
		},
	}
	cmd.Flags().StringVar(&options.name, "name", "", "Local version name (defaults to the pack name)")
	cmd.Flags().StringVar(&options.filesDir, "files-dir", "", "Directory containing manually downloaded pack files")
	cmd.Flags().BoolVar(&options.dryRun, "dry-run", false, "Inspect the import and check for missing files")
	return cmd
}

func importGame(cmd *cobra.Command, archive string, options importOptions) error {
	directory, err := currentDirectory()
	if err != nil {
		return err
	}
	launcher := engine.New(directory)
	defer launcher.Close()
	request := engine.ImportRequest{Archive: archive, Name: options.name, FilesDir: options.filesDir}

	if options.dryRun {
		preview, err := launcher.InspectImport(cmd.Context(), request)
		if preview != nil {
			if printErr := printImportPlan(cmd, *preview); printErr != nil {
				return printErr
			}
		}
		return renderImportError(cmd, err)
	}

	title := "Importing modpack…"
	if request.Name != "" {
		title = fmt.Sprintf("Importing %s…", terminalCell(request.Name))
	}
	var task engine.ImportTask
	err = withTaskProgress(cmd, launcher, title, func(ctx context.Context) (engine.TaskHandle, error) {
		var err error
		task, err = launcher.StartImport(ctx, request, interactive(cmd))
		return task.TaskHandle, err
	}, func(id engine.InputRequestID) error { return supplyModpackFiles(cmd, task, id) })
	if err != nil {
		return renderImportError(cmd, err)
	}
	result, ok := task.Result()
	if !ok {
		return errors.New("modpack import completed without a result")
	}
	message := fmt.Sprintf("Imported %s.", terminalCell(result.Name))
	if result.Modrinth > 0 {
		message += fmt.Sprintf(" Retrieved %d supplemental file(s) from Modrinth.", result.Modrinth)
	}
	if result.Optional > 0 {
		message += fmt.Sprintf(" Skipped %d optional file(s).", result.Optional)
	}
	return printSuccess(cmd.ErrOrStderr(), message)
}

func supplyModpackFiles(cmd *cobra.Command, task engine.ImportTask, id engine.InputRequestID) error {
	request, ok := task.Supplement(id)
	if !ok {
		return engine.ErrInputNotPending
	}
	if err := printMissingFiles(cmd, request.Missing); err != nil {
		return err
	}
	directory, err := promptSupplement(cmd, request.Missing, request.FilesDir)
	if err != nil {
		return err
	}
	return task.SupplyFiles(id, directory)
}

func printImportPlan(cmd *cobra.Command, preview engine.ImportPreview) error {
	rows := [][]string{
		{"Pack", preview.Pack + " " + preview.Version},
		{"Source", preview.Source},
		{"Minecraft", preview.Minecraft},
		{"Mod loader", preview.ModLoader},
		{"Game directory", preview.GameDirectory},
		{"Ready files", fmt.Sprint(preview.Ready)},
		{"Planned downloads", fmt.Sprint(preview.Downloads)},
		{"Override files", fmt.Sprint(preview.Overrides)},
		{"Optional files skipped", fmt.Sprint(preview.Optional)},
	}
	if preview.Modrinth > 0 {
		rows = append(rows, []string{"Modrinth supplements", fmt.Sprint(preview.Modrinth)})
	}
	return printTable(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, rows)
}

func renderImportError(cmd *cobra.Command, err error) error {
	var missing *engine.MissingFilesError
	if !errors.As(err, &missing) {
		return err
	}
	if err := printMissingFiles(cmd, missing.Files); err != nil {
		return err
	}
	return incompleteImport()
}

func incompleteImport() error {
	return errors.New("modpack import needs the files listed above. Retry downloads or supply verified copies with --files-dir")
}

func printMissingFiles(cmd *cobra.Command, missing []engine.MissingFile) error {
	out := cmd.ErrOrStderr()
	if _, err := fmt.Fprintf(out, "%d required file(s) still missing.\n", len(missing)); err != nil {
		return err
	}
	for _, f := range missing {
		if _, err := fmt.Fprintf(out, "  %s\n    %s\n", terminalCell(f.Name), terminalCell(f.Reason)); err != nil {
			return err
		}
		for _, line := range []string{f.Page, f.Checksum} {
			if line != "" {
				if _, err := fmt.Fprintf(out, "    %s\n", terminalCell(line)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func promptSupplement(cmd *cobra.Command, missing []engine.MissingFile, directory string) (string, error) {
	const (
		recheck = -1
		retry   = -2
		quit    = -3
	)
	choices := []huh.Option[int]{
		huh.NewOption("Choose files directory and recheck", recheck),
		huh.NewOption("Retry downloads", retry),
	}
	for i, file := range missing {
		if file.Page != "" {
			choices = append(choices, huh.NewOption("Open download link for "+terminalCell(file.Name), i))
		}
	}
	choices = append(choices, huh.NewOption("Cancel import", quit))
	for {
		action := recheck
		if err := runGameField(cmd, huh.NewSelect[int]().Title("Complete modpack import").Options(choices...).Value(&action)); err != nil {
			return "", err
		}
		switch action {
		case recheck:
			if directory == "" {
				if user, err := os.UserHomeDir(); err == nil {
					directory = filepath.Join(user, "Downloads")
				}
			}
			field := huh.NewInput().Title("Directory containing supplementary files").Value(&directory).
				Validate(func(value string) error {
					info, err := os.Stat(expandHomePath(value))
					if err != nil || !info.IsDir() {
						return errors.New("enter a directory that exists")
					}
					return nil
				})
			if err := runGameField(cmd, field); err != nil {
				return "", err
			}
			return expandHomePath(directory), nil
		case retry:
			return directory, nil
		case quit:
			return "", incompleteImport()
		default:
			page := missing[action].Page
			if err := browser.OpenURL(page); err != nil {
				if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Open this page in your browser\n%s\n", terminalCell(page)); err != nil {
					return "", err
				}
			}
		}
	}
}

func expandHomePath(value string) string {
	if value == "~" || strings.HasPrefix(value, "~/") || strings.HasPrefix(value, "~\\") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimLeft(value[1:], "/\\"))
		}
	}
	return value
}
