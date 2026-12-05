package gamesession

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/authlib"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/credential"
	"github.com/zeithrold/block/internal/microsoft"
)

type Session struct {
	Player, UUID, AccessToken, Type, XUID, ClientID, AuthlibServer string
}

type Account struct {
	store accounts.Store
	saved accounts.Account
}

func Open(selector string) (Account, error) {
	store, err := accounts.Open()
	if err != nil {
		return Account{}, err
	}
	state, err := store.Read()
	if err != nil {
		return Account{}, err
	}
	if selector == "" {
		selector = state.DefaultID
		if selector == "" {
			return Account{}, errors.New("no default account is selected\nSelect one with block-cli auth use or add one with block-cli auth add")
		}
	}
	saved, err := state.Lookup(selector)
	if err != nil {
		return Account{}, err
	}
	return Account{store: store, saved: saved}, nil
}

func (a Account) UsesAuthlib() bool {
	return a.saved.Provider == "authlib"
}

func (a Account) Acquire(ctx context.Context) (Session, error) {
	account := a.saved
	switch account.Provider {
	case "offline":
		return Session{Player: account.Name, UUID: account.PlayerID, AccessToken: "0", Type: "legacy"}, nil
	case "authlib":
		access, err := a.store.RefreshCredential(ctx, account, func(saved string) (string, string, error) {
			return authlib.Resume(ctx, account, saved)
		})
		if errors.Is(err, credential.ErrNotFound) {
			return Session{}, errors.New("saved Authlib credentials are missing; sign in again with block-cli auth add authlib")
		}
		if err != nil {
			return Session{}, err
		}
		return Session{Player: account.Name, UUID: account.PlayerID, AccessToken: access, Type: "mojang", AuthlibServer: account.Server}, nil
	case "microsoft":
		return a.microsoft(ctx)
	default:
		return Session{}, fmt.Errorf("unsupported account provider %q", account.Provider)
	}
}

func (a Account) microsoft(ctx context.Context) (Session, error) {
	account := a.saved
	client, err := microsoft.New(strings.TrimSpace(buildconfig.MicrosoftClientID))
	if err != nil {
		return Session{}, err
	}
	if account.ClientID != client.ClientID() {
		return Session{}, errors.New("the saved Microsoft account uses a different app registration; sign in again with block-cli auth add microsoft")
	}
	access, err := a.store.RefreshCredential(ctx, account, func(saved string) (string, string, error) {
		return client.Refresh(ctx, saved)
	})
	if errors.Is(err, credential.ErrNotFound) {
		return Session{}, errors.New("saved Microsoft credentials are missing; sign in again with block-cli auth add microsoft")
	}
	if err != nil {
		return Session{}, err
	}
	session, err := client.GameSession(ctx, access)
	if err != nil {
		return Session{}, err
	}
	if session.Account.PlayerID != account.PlayerID {
		return Session{}, errors.New("the Microsoft session did not match the selected Minecraft profile; sign in again")
	}
	return Session{
		Player: session.Account.Name, UUID: session.Account.PlayerID, AccessToken: session.AccessToken,
		Type: "msa", XUID: session.XUID, ClientID: client.ClientID(),
	}, nil
}
