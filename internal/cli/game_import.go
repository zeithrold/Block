package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"charm.land/huh/v2"
	"github.com/pkg/browser"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/curseforge"
	"github.com/zeithrold/block/internal/gameinstall"
	"github.com/zeithrold/block/internal/launcher"
	"github.com/zeithrold/block/internal/modpack"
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
	workspace, err := currentWorkspace()
	if err != nil {
		return err
	}
	pack, err := modpack.Open(archive)
	if err != nil {
		return err
	}
	defer func() { _ = pack.Close() }()
	if options.name == "" {
		options.name = defaultPackName(pack.Name)
	}
	if !options.dryRun {
		if err := workspace.CheckPackIsolation(); err != nil {
			return err
		}
	}
	if _, err := gameinstall.ParseLoader(pack.ModLoader); err != nil {
		return fmt.Errorf("modpack requires %s: %w", terminalCell(pack.ModLoader), err)
	}
	if !options.dryRun {
		if err := checkImportName(workspace, options.name); err != nil {
			return err
		}
	}
	var client curseforge.Client
	if pack.NeedsCurseForgeKey() {
		client, err = curseforge.New(buildconfig.CurseForgeAPIKey)
		if err != nil {
			return err
		}
	}
	plan, err := pack.Resolve(cmd.Context(), options.name, client)
	if err != nil {
		return err
	}
	if options.dryRun {
		_, summary, err := plan.Prepare(cmd.Context(), workspace.Root(), options.filesDir, client, true)
		if err != nil {
			return err
		}
		return printImportPlan(cmd, workspace, pack, options.name, summary)
	}
	if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Importing %s…\n", terminalCell(options.name)); err != nil {
		return err
	}
	for {
		ready, summary, err := plan.Prepare(cmd.Context(), workspace.Root(), options.filesDir, client, false)
		if err != nil {
			return err
		}
		if len(summary.Missing) == 0 {
			req := gameinstall.Request{Name: options.name, Version: pack.Minecraft, ModLoader: pack.ModLoader}
			if err := gameinstall.NewCatalog().Import(cmd.Context(), workspace, req, pack.Modpack, ready.Install); err != nil {
				return err
			}
			message := fmt.Sprintf("Imported %s.", terminalCell(options.name))
			if summary.Modrinth > 0 {
				message += fmt.Sprintf(" Retrieved %d supplemental file(s) from Modrinth.", summary.Modrinth)
			}
			if pack.Optional > 0 {
				message += fmt.Sprintf(" Skipped %d optional file(s).", pack.Optional)
			}
			return printSuccess(cmd.ErrOrStderr(), message)
		}
		if err := printMissingFiles(cmd, summary.Missing); err != nil {
			return err
		}
		if !interactive(cmd) {
			return incompleteImport()
		}
		options.filesDir, err = promptSupplement(cmd, summary.Missing, options.filesDir)
		if err != nil {
			return err
		}
	}
}

func defaultPackName(name string) string {
	var label strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), r == '-', r == '_', r == '.':
			label.WriteRune(r)
		case label.Len() != 0:
			s := label.String()
			if s[len(s)-1] != '-' {
				label.WriteByte('-')
			}
		}
		if label.Len() >= 100 {
			break
		}
	}
	value := strings.Trim(label.String(), "-.")
	if value == "" {
		return "modpack"
	}
	// Use the same fallback on all systems for common reserved Windows names.
	stem, _, _ := strings.Cut(strings.ToUpper(value), ".")
	switch stem {
	case "CON", "PRN", "AUX", "NUL":
		return "pack-" + value
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) {
		return "pack-" + value
	}
	return value
}

func checkImportName(workspace launcher.Workspace, name string) error {
	if !launcher.ValidVersionID(name) {
		return fmt.Errorf("invalid local version name %q", name)
	}
	_, err := os.Lstat(filepath.Join(workspace.Root(), "versions", name))
	if err == nil {
		return fmt.Errorf("version %q already exists. Choose a different name", name)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func printImportPlan(cmd *cobra.Command, workspace launcher.Workspace, pack *modpack.Pack, name string, summary modpack.Summary) error {
	_, optional, overrides := pack.FileCounts()
	loader := pack.ModLoader
	if loader == "" {
		loader = "none"
	}
	rows := [][]string{
		{"Pack", pack.Name + " " + pack.Version},
		{"Source", pack.Source},
		{"Minecraft", pack.Minecraft},
		{"Mod loader", loader},
		{"Game directory", filepath.Join(workspace.Root(), "versions", name)},
		{"Ready files", fmt.Sprint(summary.Ready)},
		{"Planned downloads", fmt.Sprint(summary.Downloads)},
		{"Override files", fmt.Sprint(overrides)},
		{"Optional files skipped", fmt.Sprint(optional)},
	}
	if summary.Modrinth > 0 {
		rows = append(rows, []string{"Modrinth supplements", fmt.Sprint(summary.Modrinth)})
	}

	if err := printTable(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, rows); err != nil {
		return err
	}
	if len(summary.Missing) > 0 {
		if err := printMissingFiles(cmd, summary.Missing); err != nil {
			return err
		}
		return incompleteImport()
	}
	return workspace.CheckPackIsolation()
}

func incompleteImport() error {
	return errors.New("modpack import needs the files listed above. Retry downloads or supply verified copies with --files-dir")
}

func printMissingFiles(cmd *cobra.Command, missing []modpack.Missing) error {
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

func promptSupplement(cmd *cobra.Command, missing []modpack.Missing, directory string) (string, error) {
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
