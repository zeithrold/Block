package engine

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/authlib"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/microsoft"
)

type MicrosoftAuthorization = microsoft.Authorization

type MicrosoftSignInError struct {
	Cause    error
	Reason   string
	NextStep string
}

func (e *MicrosoftSignInError) Error() string { return e.Reason }
func (e *MicrosoftSignInError) Unwrap() error { return e.Cause }

type MicrosoftSignInTask struct{ SignInTask }

func (t MicrosoftSignInTask) Authorization(id InputRequestID) (MicrosoftAuthorization, bool) {
	request, ok := t.inputPayload(id).(MicrosoftAuthorization)
	return request, ok
}

// AcknowledgeAuthorization resumes the sign-in after the application has
// presented the URL or device code to the user.
func (t MicrosoftSignInTask) AcknowledgeAuthorization(id InputRequestID) error {
	return t.submitInput(id, struct{}{})
}

func (e *Engine) StartMicrosoftSignIn(ctx context.Context, deviceCode bool) (MicrosoftSignInTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Sign in to Microsoft",
		work: func(run taskRun) (any, error) { return microsoftSignIn(run, deviceCode) },
	})
	return MicrosoftSignInTask{SignInTask{task}}, err
}

func microsoftSignIn(run taskRun, deviceCode bool) (Account, error) {
	client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
	if err != nil {
		return Account{}, microsoftSignInError(err, "Use a Block build configured with a Microsoft Client ID")
	}
	store, err := accounts.Open()
	if err != nil {
		return Account{}, microsoftSignInError(err, "Check that Block can access your user configuration directory")
	}
	if err := store.ProbeCredentials(); err != nil {
		return Account{}, microsoftSignInError(err, "Unlock or start your system credential store, then try again")
	}
	token, err := client.Acquire(run.ctx, deviceCode, func(ctx context.Context, prompt microsoft.Authorization) error {
		_, err := run.awaitInputUntil(ctx, prompt)
		return err
	})
	if err != nil {
		return Account{}, microsoftSignInError(err, "Start sign-in again and complete authorization in the browser")
	}
	run.report("Checking Minecraft account")
	account, err := client.MinecraftAccount(run.ctx, token)
	if err != nil {
		return Account{}, microsoftSignInError(err, "Start sign-in again. If it still fails, report the reason shown above")
	}
	if err := store.AddWithCommit(run.ctx, account, token.RefreshToken, run.commit); err != nil {
		return Account{}, microsoftSignInError(err, "Check the system credential store and your account directory, then try again")
	}
	return account, nil
}

func microsoftSignInError(err error, fallback string) error {
	report := &MicrosoftSignInError{Cause: err, Reason: err.Error(), NextStep: fallback}
	var failure *microsoft.SignInFailure
	if errors.As(err, &failure) {
		report.Reason, report.NextStep = failure.Reason, failure.NextStep
	}
	return report
}

type (
	AuthlibCredentialsRequest struct{ ServerName, ServerURL string }
	AuthlibProfile            = authlib.Profile
	AuthlibProfileRequest     struct{ Profiles []AuthlibProfile }
)

type authlibCredentials struct{ username, password string }

type AuthlibSignInTask struct{ SignInTask }

func (t AuthlibSignInTask) CredentialsRequest(id InputRequestID) (AuthlibCredentialsRequest, bool) {
	request, ok := t.inputPayload(id).(AuthlibCredentialsRequest)
	return request, ok
}

func (t AuthlibSignInTask) ProvideCredentials(id InputRequestID, username, password string) error {
	if _, ok := t.CredentialsRequest(id); !ok {
		return ErrInputNotPending
	}
	return t.submitInput(id, authlibCredentials{strings.TrimSpace(username), password})
}

func (t AuthlibSignInTask) ProfileRequest(id InputRequestID) (AuthlibProfileRequest, bool) {
	request, ok := t.inputPayload(id).(AuthlibProfileRequest)
	request.Profiles = slices.Clone(request.Profiles)
	return request, ok
}

func (t AuthlibSignInTask) SelectProfile(id InputRequestID, profileID string) error {
	if _, ok := t.inputPayload(id).(AuthlibProfileRequest); !ok {
		return ErrInputNotPending
	}
	return t.submitInput(id, profileID)
}

func (e *Engine) StartAuthlibSignIn(ctx context.Context, address string) (AuthlibSignInTask, error) {
	task, err := e.tasks.start(ctx, taskSpec{
		name: "Sign in to Authlib",
		work: func(run taskRun) (any, error) { return authlibSignIn(run, address) },
	})
	return AuthlibSignInTask{SignInTask{task}}, err
}

func authlibSignIn(run taskRun, address string) (Account, error) {
	store, err := accounts.Open()
	if err != nil {
		return Account{}, err
	}
	if err := store.ProbeCredentials(); err != nil {
		return Account{}, err
	}
	server, err := authlib.Discover(run.ctx, address)
	if err != nil {
		return Account{}, err
	}
	reply, err := run.awaitInput(AuthlibCredentialsRequest{ServerName: server.Name(), ServerURL: server.Root()})
	if err != nil {
		return Account{}, err
	}
	login, ok := reply.(authlibCredentials)
	if !ok {
		return Account{}, errors.New("invalid Authlib credentials response")
	}
	run.report("Verifying credentials")
	pending, err := server.Login(run.ctx, login.username, login.password)
	if err != nil {
		return Account{}, err
	}
	profiles := pending.Profiles()
	profileID := profiles[0].ID
	if len(profiles) > 1 {
		reply, err := run.awaitInput(AuthlibProfileRequest{Profiles: profiles})
		if err != nil {
			return Account{}, err
		}
		var ok bool
		profileID, ok = reply.(string)
		if !ok {
			return Account{}, errors.New("invalid Authlib profile response")
		}
	}
	run.report("Preparing Minecraft profile")
	account, credential, err := pending.Bind(run.ctx, profileID)
	if err != nil {
		return Account{}, err
	}
	return account, store.AddWithCommit(run.ctx, account, credential, run.commit)
}
