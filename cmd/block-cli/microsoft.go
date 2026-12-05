package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/microsoft"
)

func newMicrosoftCommand() *cobra.Command {
	var deviceCode bool
	cmd := &cobra.Command{
		Use: "microsoft", Short: "Authorize a Microsoft account", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
			if err != nil {
				return reportSignInFailure(err, "Use a Block build configured with a Microsoft Client ID")
			}
			store, err := accounts.Open()
			if err != nil {
				return reportSignInFailure(err, "Check that Block can access your user configuration directory")
			}
			if err := store.ProbeCredentials(); err != nil {
				return reportSignInFailure(err, "Unlock or start your system credential store, then try again")
			}
			token, err := client.Acquire(cmd.Context(), cmd.ErrOrStderr(), deviceCode)
			if err != nil {
				return reportSignInFailure(err, "Start sign-in again and complete authorization in the browser")
			}
			var account accounts.Account
			if err := withProgress(cmd, "Checking Minecraft account", func(ctx context.Context) error {
				var err error
				account, err = client.MinecraftAccount(ctx, token)
				return err
			}); err != nil {
				return reportSignInFailure(err, "Start sign-in again. If it still fails, report the reason shown above")
			}
			if err := store.Add(cmd.Context(), account, token.RefreshToken); err != nil {
				return reportSignInFailure(err, "Check the system credential store and your account directory, then try again")
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Signed in as %s.", account.Name))
		},
	}
	cmd.Flags().BoolVar(&deviceCode, "device-code", false, "Authorize using a URL and a device code")
	return cmd
}

type signInReport struct {
	cause    error
	reason   string
	nextStep string
}

func reportSignInFailure(err error, fallback string) error {
	report := &signInReport{cause: err, reason: err.Error(), nextStep: fallback}
	var failure *microsoft.SignInFailure
	switch {
	case errors.As(err, &failure):
		report.reason, report.nextStep = failure.Reason, failure.NextStep
	case errors.Is(err, context.Canceled):
		report.reason = "Sign-in was canceled"
		report.nextStep = "Run the command again when you are ready"
	case errors.Is(err, context.DeadlineExceeded):
		report.reason = "Sign-in timed out"
		report.nextStep = "Run the command again and complete authorization before it expires"
	}
	return report
}

func (e *signInReport) Error() string {
	return signInSentence(e.reason) + "\n" + signInSentence(e.nextStep)
}

func (e *signInReport) Unwrap() error { return e.cause }

func signInSentence(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	first, size := utf8.DecodeRuneInString(text)
	if size == 0 {
		return ""
	}
	text = string(unicode.ToUpper(first)) + text[size:]
	if !strings.ContainsRune(".!?", rune(text[len(text)-1])) {
		text += "."
	}
	return text
}
