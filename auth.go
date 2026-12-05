package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/microsoft"
)

func newAuthCommand() *cobra.Command {
	auth := &cobra.Command{Use: "auth", Short: "Manage Minecraft accounts"}
	add := &cobra.Command{Use: "add", Short: "Add an account"}
	var deviceCode bool
	microsoftCmd := &cobra.Command{
		Use: "microsoft", Short: "Authorize a Microsoft account", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
			if err != nil {
				return err
			}
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			if err := store.ProbeCredentials(); err != nil {
				return err
			}
			token, err := client.Acquire(cmd.Context(), cmd.ErrOrStderr(), deviceCode)
			if err != nil {
				return err
			}
			var account accounts.Account
			if err := withProgress(cmd, "Checking Minecraft account", func(ctx context.Context) error {
				var err error
				account, err = client.MinecraftAccount(ctx, token)
				return err
			}); err != nil {
				return err
			}
			if err := store.Add(cmd.Context(), account, token.RefreshToken); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return nil
		},
	}
	microsoftCmd.Flags().BoolVar(&deviceCode, "device-code", false, "Authorize using a URL and a device code")
	add.AddCommand(microsoftCmd, &cobra.Command{
		Use: "offline <name>", Short: "Add a local offline player", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			account, err := accounts.Offline(args[0])
			if err != nil {
				return err
			}
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			if err := store.Add(cmd.Context(), account, ""); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return nil
		},
	})
	auth.AddCommand(add, newAuthQuery("list"), newAuthQuery("status"), newAuthUse(), newAuthRemove())
	return auth
}

func newAuthQuery(name string) *cobra.Command {
	var asJSON bool
	short := "List saved accounts"
	if name == "status" {
		short = "Show the selected account and local credential state"
	}
	cmd := &cobra.Command{
		Use: name, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			state, err := store.Read()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if name == "status" {
				status := struct {
					Account     *accounts.Account `json:"account"`
					Credentials string            `json:"credentials"`
				}{Credentials: "no_default_account"}
				if state.DefaultID != "" {
					account, err := state.Lookup(state.DefaultID)
					if err != nil {
						return err
					}
					status.Account = &account
					status.Credentials = store.CredentialState(account, strings.ToLower(strings.TrimSpace(buildconfig.MicrosoftClientID)))
				}
				if asJSON {
					return json.NewEncoder(out).Encode(status)
				}
				if status.Account == nil {
					fmt.Fprintln(out, "No default account.")
				} else {
					fmt.Fprintf(out, "%s (%s): %s\n", status.Account.Name, status.Account.ID, status.Credentials)
				}
				return nil
			}
			if asJSON {
				return json.NewEncoder(out).Encode(state)
			}
			if len(state.Accounts) == 0 {
				fmt.Fprintln(out, "No saved accounts.")
			}
			for _, account := range state.Accounts {
				marker := " "
				if account.ID == state.DefaultID {
					marker = "*"
				}
				fmt.Fprintf(out, "%s %s\t%s\t%s\n", marker, account.Name, account.Provider, account.ID)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Write JSON to standard output")
	return cmd
}

func newAuthUse() *cobra.Command {
	return &cobra.Command{
		Use: "use [account]", Short: "Set the default account", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			var selector string
			if len(args) == 1 {
				selector = args[0]
			} else {
				if !interactive(cmd) {
					return errors.New("specify an account ID or name when running without a terminal")
				}
				state, err := store.Read()
				if err != nil {
					return err
				}
				if len(state.Accounts) == 0 {
					return errors.New("no saved accounts")
				}
				options := make([]huh.Option[string], 0, len(state.Accounts))
				for _, account := range state.Accounts {
					label := fmt.Sprintf("%s (%s) · %s", account.Name, account.Provider, account.ID)
					options = append(options, huh.NewOption(label, account.ID).Selected(account.ID == state.DefaultID))
				}
				field := huh.NewSelect[string]().Title("Default Minecraft account").Options(options...).Value(&selector)
				if err := huh.NewForm(huh.NewGroup(field)).WithInput(cmd.InOrStdin()).WithOutput(cmd.ErrOrStderr()).RunWithContext(cmd.Context()); err != nil {
					return err
				}
			}
			account, err := store.Use(cmd.Context(), selector)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return nil
		},
	}
}

func newAuthRemove() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use: "remove <account>", Short: "Remove a saved account", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			selector := args[0]
			if !yes && interactive(cmd) {
				state, err := store.Read()
				if err != nil {
					return err
				}
				account, err := state.Lookup(selector)
				if err != nil {
					return err
				}
				var confirm bool
				field := huh.NewConfirm().Title(fmt.Sprintf("Remove %s (%s)?", account.Name, account.Provider)).Value(&confirm)
				if err := huh.NewForm(huh.NewGroup(field)).WithInput(cmd.InOrStdin()).WithOutput(cmd.ErrOrStderr()).RunWithContext(cmd.Context()); err != nil {
					return err
				}
				if !confirm {
					return nil
				}
				selector = account.ID
			}
			account, err := store.Remove(cmd.Context(), selector)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), account.ID)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Skip interactive confirmation")
	return cmd
}

func interactive(cmd *cobra.Command) bool {
	in, inOK := cmd.InOrStdin().(*os.File)
	out, outOK := cmd.ErrOrStderr().(*os.File)
	return inOK && outOK && term.IsTerminal(in.Fd()) && term.IsTerminal(out.Fd())
}
