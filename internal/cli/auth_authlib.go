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

func newAuthlibCommand() *cobra.Command {
	return &cobra.Command{
		Use: "authlib <server>", Short: "Sign in to an external Authlib server", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !interactive(cmd) {
				return errors.New("a terminal is required to enter Authlib credentials")
			}
			launcher := engine.New("")
			defer launcher.Close()
			var task engine.AuthlibSignInTask
			err := withTaskProgress(cmd, launcher, "", func(ctx context.Context) (engine.TaskHandle, error) {
				var err error
				task, err = launcher.StartAuthlibSignIn(ctx, args[0])
				return task.TaskHandle, err
			}, func(id engine.InputRequestID) error { return authlibInput(cmd, task, id) })
			if err != nil {
				return err
			}
			account, ok := task.Result()
			if !ok {
				return errors.New("sign-in finished without an Authlib account")
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Signed in as %s.", account.Name))
		},
	}
}

func authlibInput(cmd *cobra.Command, task engine.AuthlibSignInTask, id engine.InputRequestID) error {
	if request, ok := task.CredentialsRequest(id); ok {
		serverName := strings.TrimSpace(terminalCell(request.ServerName))
		if serverName == "" {
			serverName = "Authlib"
		}
		if _, err := fmt.Fprintf(cmd.ErrOrStderr(), "Signing in to %s (%s)\n", serverName, request.ServerURL); err != nil {
			return err
		}
		var username, password string
		login := huh.NewInput().Title("Username for " + serverName).Value(&username)
		secret := huh.NewInput().Title("Password for " + serverName).EchoMode(huh.EchoModePassword).Value(&password)
		if err := authlibForm(cmd, login, secret); err != nil {
			return err
		}
		return task.ProvideCredentials(id, username, password)
	}
	request, ok := task.ProfileRequest(id)
	if !ok {
		return engine.ErrInputNotPending
	}
	nameCounts := make(map[string]int, len(request.Profiles))
	for _, profile := range request.Profiles {
		nameCounts[strings.ToLower(profile.Name)]++
	}
	options := make([]huh.Option[string], 0, len(request.Profiles))
	for _, profile := range request.Profiles {
		label := terminalCell(profile.Name)
		if nameCounts[strings.ToLower(profile.Name)] > 1 {
			label += " (" + profile.ID + ")"
		}
		options = append(options, huh.NewOption(label, profile.ID))
	}
	profileID := request.Profiles[0].ID
	field := huh.NewSelect[string]().Title("Choose your Minecraft profile").Options(options...).Value(&profileID)
	if err := authlibForm(cmd, field); err != nil {
		return err
	}
	return task.SelectProfile(id, profileID)
}

func authlibForm(cmd *cobra.Command, fields ...huh.Field) error {
	return huh.NewForm(huh.NewGroup(fields...)).
		WithInput(cmd.InOrStdin()).
		WithOutput(cmd.ErrOrStderr()).
		RunWithContext(cmd.Context())
}
