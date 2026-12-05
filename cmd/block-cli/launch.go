package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/authlib"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/credential"
	"github.com/zeithrold/block/internal/javaruntime"
	"github.com/zeithrold/block/internal/launcher"
	"github.com/zeithrold/block/internal/microsoft"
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
	workspace, err := currentWorkspace()
	if err != nil {
		return err
	}
	versions, err := workspace.Discover()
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

type launchOptions struct {
	java, account string
	dryRun        bool
}

func newLaunchCommand() *cobra.Command {
	var options launchOptions
	cmd := &cobra.Command{
		Use: "launch <version>", Short: "Launch an installed Minecraft version",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return launchVersion(cmd, args[0], options)
		},
	}
	cmd.Flags().StringVar(&options.java, "java", "", "Use a registered Java runtime by name")
	cmd.Flags().StringVar(&options.account, "account", "", "Use a saved account by name or ID")
	cmd.Flags().BoolVar(&options.dryRun, "dry-run", false, "Show the launch plan and check local files")
	return cmd
}

func currentWorkspace() (launcher.Workspace, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return launcher.Workspace{}, fmt.Errorf("find current working directory: %w", err)
	}
	return launcher.NewWorkspace(cwd), nil
}

func launchVersion(cmd *cobra.Command, id string, options launchOptions) error {
	ctx := cmd.Context()
	workspace, err := currentWorkspace()
	if err != nil {
		return err
	}
	settings, err := workspace.Settings()
	if err != nil {
		return err
	}
	version, err := workspace.Resolve(id)
	if err != nil {
		return err
	}
	registry, err := javaruntime.Open()
	if err != nil {
		return err
	}
	requested := options.java
	if requested == "" {
		requested = settings.Java.Runtime
	}
	java, err := registry.Select(ctx, requested, version.JavaMajor())
	if err != nil {
		return err
	}
	plan, err := workspace.Plan(version, settings, java)
	if err != nil {
		return err
	}
	if options.dryRun {
		if err := printTable(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, [][]string{
			{"Version", plan.Version},
			{"Java", fmt.Sprintf("%s (Java %s, %s)", plan.Java.Name, plan.Java.Version, plan.Java.Arch)},
			{"Java executable", plan.Java.Executable},
			{"Data mode", settings.Launch.DataMode},
			{"Game directory", plan.GameDir},
		}); err != nil {
			return err
		}
		return plan.Validate()
	}
	if err := plan.Validate(); err != nil {
		return err
	}
	store, err := accounts.Open()
	if err != nil {
		return err
	}
	account, err := launchAccount(store, options.account)
	if err != nil {
		return err
	}
	return plan.Run(ctx, account.Provider == "authlib", func(ctx context.Context) (launcher.Session, error) {
		session, err := gameSession(ctx, store, account)
		if err != nil {
			return launcher.Session{}, err
		}
		_, err = fmt.Fprintf(cmd.ErrOrStderr(), "Launching Minecraft %s as %s.\n", plan.Version, session.Player)
		return session, err
	}, cmd.OutOrStdout(), cmd.ErrOrStderr())
}

func launchAccount(store accounts.Store, selector string) (accounts.Account, error) {
	state, err := store.Read()
	if err != nil {
		return accounts.Account{}, err
	}
	if selector == "" {
		selector = state.DefaultID
		if selector == "" {
			return accounts.Account{}, errors.New("select an account with block-cli auth use or add one with block-cli auth add")
		}
	}
	return state.Lookup(selector)
}

func gameSession(ctx context.Context, store accounts.Store, account accounts.Account) (launcher.Session, error) {
	switch account.Provider {
	case "offline":
		return launcher.Session{Player: account.Name, UUID: account.PlayerID, AccessToken: "0", Type: "legacy"}, nil
	case "authlib":
		access, err := store.RefreshCredential(ctx, account, func(saved string) (string, string, error) {
			return authlib.Resume(ctx, account, saved)
		})
		if errors.Is(err, credential.ErrNotFound) {
			return launcher.Session{}, errors.New("saved Authlib credentials are missing; sign in again with block-cli auth add authlib")
		}
		if err != nil {
			return launcher.Session{}, err
		}
		return launcher.Session{Player: account.Name, UUID: account.PlayerID, AccessToken: access, Type: "mojang", AuthlibServer: account.Server}, nil
	case "microsoft":
		return microsoftGameSession(ctx, store, account)
	default:
		return launcher.Session{}, fmt.Errorf("unsupported account provider %q", account.Provider)
	}
}

func microsoftGameSession(ctx context.Context, store accounts.Store, account accounts.Account) (launcher.Session, error) {
	client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
	if err != nil {
		return launcher.Session{}, err
	}
	if account.ClientID != client.ClientID() {
		return launcher.Session{}, errors.New("the saved Microsoft account uses a different app registration; sign in again with block-cli auth add microsoft")
	}
	access, err := store.RefreshCredential(ctx, account, func(saved string) (string, string, error) {
		return client.Refresh(ctx, saved)
	})
	if errors.Is(err, credential.ErrNotFound) {
		return launcher.Session{}, errors.New("saved Microsoft credentials are missing; sign in again with block-cli auth add microsoft")
	}
	if err != nil {
		return launcher.Session{}, err
	}
	session, err := client.GameSession(ctx, access)
	if err != nil {
		return launcher.Session{}, err
	}
	if session.Account.PlayerID != account.PlayerID {
		return launcher.Session{}, errors.New("the Microsoft session did not match the selected Minecraft profile; sign in again")
	}
	return launcher.Session{
		Player: session.Account.Name, UUID: session.Account.PlayerID, AccessToken: session.AccessToken,
		Type: "msa", XUID: session.XUID, ClientID: client.ClientID(),
	}, nil
}
