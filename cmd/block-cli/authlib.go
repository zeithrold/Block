package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/authlib"
)

func newAuthlibCommand() *cobra.Command {
	return &cobra.Command{
		Use: "authlib <server>", Short: "Sign in to an external Authlib server", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !interactive(cmd) {
				return errors.New("a terminal is required to enter Authlib credentials")
			}
			store, err := accounts.Open()
			if err != nil {
				return err
			}
			if err := store.ProbeCredentials(); err != nil {
				return err
			}
			server, err := authlib.Discover(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			serverName := strings.TrimSpace(terminalCell(server.Name()))
			if serverName == "" {
				serverName = "Authlib"
			}
			if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Signing in to %s (%s)\n", serverName, server.Root()); err != nil {
				return err
			}
			var username, password string
			login := huh.NewInput().Title("Username for " + serverName).Value(&username)
			secret := huh.NewInput().Title("Password for " + serverName).EchoMode(huh.EchoModePassword).Value(&password)
			if err := authlibForm(cmd, login, secret); err != nil {
				return err
			}
			var pending authlib.PendingLogin
			err = withProgress(cmd, "Verifying credentials", func(ctx context.Context) error {
				var err error
				pending, err = server.Login(ctx, strings.TrimSpace(username), password)
				return err
			})
			if err != nil {
				return err
			}
			profiles := pending.Profiles()
			id := profiles[0].ID
			if len(profiles) > 1 {
				nameCounts := make(map[string]int, len(profiles))
				for _, profile := range profiles {
					nameCounts[strings.ToLower(profile.Name)]++
				}
				options := make([]huh.Option[string], 0, len(profiles))
				for _, profile := range profiles {
					label := profile.Name
					if nameCounts[strings.ToLower(profile.Name)] > 1 {
						label += " (" + profile.ID + ")"
					}
					options = append(options, huh.NewOption(label, profile.ID))
				}
				field := huh.NewSelect[string]().Title("Choose your Minecraft profile").Options(options...).Value(&id)
				if err := authlibForm(cmd, field); err != nil {
					return err
				}
			}
			var account accounts.Account
			var credential string
			err = withProgress(cmd, "Preparing Minecraft profile", func(ctx context.Context) error {
				var err error
				account, credential, err = pending.Bind(ctx, id)
				return err
			})
			if err != nil {
				return err
			}
			if err := store.Add(cmd.Context(), account, credential); err != nil {
				return err
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Signed in as %s.", account.Name))
		},
	}
}

func authlibForm(cmd *cobra.Command, fields ...huh.Field) error {
	return huh.NewForm(huh.NewGroup(fields...)).
		WithInput(cmd.InOrStdin()).
		WithOutput(cmd.ErrOrStderr()).
		RunWithContext(cmd.Context())
}
