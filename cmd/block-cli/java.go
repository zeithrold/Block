package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/javaruntime"
)

func newJavaCommand() *cobra.Command {
	java := &cobra.Command{Use: "java", Short: "Manage registered Java runtimes"}
	java.AddCommand(
		&cobra.Command{
			Use: "add <name> <executable>", Short: "Register an installed Java runtime",
			Args: cobra.ExactArgs(2),
			RunE: func(cmd *cobra.Command, args []string) error {
				registry, err := javaruntime.Open()
				if err != nil {
					return err
				}
				entry, err := registry.Add(cmd.Context(), args[0], args[1])
				if err != nil {
					return err
				}
				return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Registered %s (Java %s, %s).", entry.Name, entry.Version, entry.Arch))
			},
		},
		&cobra.Command{
			Use: "list", Short: "List registered Java runtimes",
			Args: cobra.NoArgs,
			RunE: listJava,
		},
		&cobra.Command{
			Use: "use <name>", Short: "Set the default runtime for its Java major version",
			Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				registry, err := javaruntime.Open()
				if err != nil {
					return err
				}
				entry, err := registry.Use(cmd.Context(), args[0])
				if err != nil {
					return err
				}
				return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Using %s by default for Java %d.", entry.Name, entry.Major))
			},
		},
		&cobra.Command{
			Use: "remove <name>", Short: "Remove a Java runtime from the registry",
			Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				registry, err := javaruntime.Open()
				if err != nil {
					return err
				}
				if err := registry.Remove(cmd.Context(), args[0]); err != nil {
					return err
				}
				return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Removed Java runtime %s from the registry.", args[0]))
			},
		},
	)
	return java
}

func listJava(cmd *cobra.Command, _ []string) error {
	registry, err := javaruntime.Open()
	if err != nil {
		return err
	}
	entries, err := registry.List(cmd.Context())
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if len(entries) == 0 {
		_, err := fmt.Fprintln(out, "No registered Java runtimes. Run block-cli java add <name> <executable>.")
		return err
	}
	rows := make([][]string, 0, len(entries))
	for _, entry := range entries {
		version := entry.Version
		if entry.Problem != nil {
			version = "Unavailable"
			if _, err := fmt.Fprintln(cmd.ErrOrStderr(), terminalCell(entry.Problem.Error())); err != nil {
				return err
			}
		}
		marker := ""
		if entry.Default {
			marker = "Yes"
		}
		rows = append(rows, []string{entry.Name, version, entry.Arch, marker, entry.Executable})
	}
	return printTable(out, []string{"NAME", "JAVA", "ARCH", "DEFAULT", "EXECUTABLE"}, rows)
}
