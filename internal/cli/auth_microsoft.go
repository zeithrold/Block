package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pkg/browser"
	"github.com/spf13/cobra"

	"github.com/zeithrold/block/internal/engine"
)

func newMicrosoftCommand() *cobra.Command {
	var deviceCode bool
	cmd := &cobra.Command{
		Use: "microsoft", Short: "Authorize a Microsoft account", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			launcher := engine.New("")
			defer launcher.Close()
			var task engine.MicrosoftSignInTask
			err := withTaskProgress(cmd, launcher, "", func(ctx context.Context) (engine.TaskHandle, error) {
				var err error
				task, err = launcher.StartMicrosoftSignIn(ctx, deviceCode)
				return task.TaskHandle, err
			}, func(id engine.InputRequestID) error {
				request, ok := task.Authorization(id)
				if !ok {
					return engine.ErrInputNotPending
				}
				if err := presentAuthorization(cmd.ErrOrStderr(), request, browser.OpenURL); err != nil {
					return err
				}
				return task.AcknowledgeAuthorization(id)
			})
			if err != nil {
				return reportSignInFailure(err, "Start sign-in again and complete authorization in the browser")
			}
			account, ok := task.Result()
			if !ok {
				return errors.New("sign-in finished without a Microsoft account")
			}
			return printSuccess(cmd.ErrOrStderr(), fmt.Sprintf("Signed in as %s.", account.Name))
		},
	}
	cmd.Flags().BoolVar(&deviceCode, "device-code", false, "Authorize using a URL and a device code")
	return cmd
}

func presentAuthorization(out io.Writer, request engine.MicrosoftAuthorization, openBrowser func(string) error) error {
	if request.UserCode != "" {
		_, err := fmt.Fprintf(out, "Open %s and enter code %s. Press Ctrl+C to cancel.\n", request.URL, request.UserCode)
		return err
	}
	if _, err := fmt.Fprintf(out, "Complete Microsoft sign-in in the browser. Press Ctrl+C to cancel.\n  %s\n", request.URL); err != nil {
		return err
	}
	if err := openBrowser(request.URL); err != nil {
		_, err := fmt.Fprintln(out, "Could not open the browser automatically. Open the link above manually.")
		return err
	}
	return nil
}

type signInReport struct {
	cause    error
	reason   string
	nextStep string
}

func reportSignInFailure(err error, fallback string) error {
	report := &signInReport{cause: err, reason: err.Error(), nextStep: fallback}
	var failure *engine.MicrosoftSignInError
	switch {
	case errors.Is(err, context.Canceled):
		report.reason = "Sign-in was canceled"
		report.nextStep = "Run the command again when you are ready"
	case errors.Is(err, context.DeadlineExceeded):
		report.reason = "Sign-in timed out"
		report.nextStep = "Run the command again and complete authorization before it expires"
	case errors.As(err, &failure):
		report.reason, report.nextStep = failure.Reason, failure.NextStep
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
