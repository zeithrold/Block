package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/curseforge"
)

func newCurseForgeCommand() *cobra.Command {
	root := &cobra.Command{Use: "curseforge", Short: "Search and download Minecraft files on CurseForge"}
	var limit int
	var asJSON bool
	search := &cobra.Command{
		Use: "search <query>", Short: "Search CurseForge projects", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(args[0]) == "" || limit < 1 || limit > 50 {
				return errors.New("provide a nonempty query and a limit between 1 and 50")
			}
			client, err := curseforge.New(buildconfig.CurseForgeAPIKey)
			if err != nil {
				return err
			}
			projects, err := client.Search(cmd.Context(), args[0], limit)
			if err != nil {
				return err
			}
			if asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(projects)
			}
			out := cmd.OutOrStdout()
			if _, ok := terminalFile(out); ok {
				if len(projects) == 0 {
					_, err := fmt.Fprintln(out, "No CurseForge projects found.")
					return err
				}
				rows := make([][]string, 0, len(projects))
				for _, project := range projects {
					rows = append(rows, []string{strconv.FormatInt(project.ID, 10), project.Name, project.Slug})
				}
				return printTable(out, []string{"PROJECT ID", "PROJECT", "SLUG"}, rows)
			}
			for _, project := range projects {
				if _, err := fmt.Fprintf(out, "%d\t%s\t%s\n", project.ID, project.Slug, project.Name); err != nil {
					return err
				}
			}
			return nil
		},
	}
	search.Flags().IntVar(&limit, "limit", 20, "Maximum projects to return")
	search.Flags().BoolVar(&asJSON, "json", false, "Write JSON to standard output")
	var output string
	download := &cobra.Command{
		Use: "download <project-id> <file-id>", Short: "Download an available CurseForge file", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(output) == "" {
				return errors.New("provide a destination file with --output")
			}
			projectID, projectErr := strconv.ParseInt(args[0], 10, 64)
			fileID, fileErr := strconv.ParseInt(args[1], 10, 64)
			if projectErr != nil || fileErr != nil || projectID <= 0 || fileID <= 0 {
				return errors.New("project ID and file ID must be positive integers")
			}
			client, err := curseforge.New(buildconfig.CurseForgeAPIKey)
			if err != nil {
				return err
			}
			if err := withProgress(cmd, "Downloading CurseForge file", func(ctx context.Context) error {
				return client.Download(ctx, projectID, fileID, output)
			}); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), output)
			return err
		},
	}
	download.Flags().StringVarP(&output, "output", "o", "", "Destination file (required)")
	_ = download.MarkFlagRequired("output")
	root.AddCommand(search, download)
	return root
}
