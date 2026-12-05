package engine

import (
	"context"
	"strings"

	"github.com/zeithrold/block/internal/accounts"
	"github.com/zeithrold/block/internal/buildconfig"
)

type (
	Account     = accounts.Account
	AccountList = accounts.State
)

type AccountStatus struct {
	Account *Account `json:"account"`
	State   string   `json:"credentials"`
}

func (e *Engine) ListAccounts() (AccountList, error) {
	store, err := accounts.Open()
	if err != nil {
		return AccountList{}, err
	}
	return store.Read()
}

func (e *Engine) FindAccount(selector string) (Account, error) {
	state, err := e.ListAccounts()
	if err != nil {
		return Account{}, err
	}
	return state.Lookup(selector)
}

func (e *Engine) DefaultAccountStatus() (AccountStatus, error) {
	store, err := accounts.Open()
	if err != nil {
		return AccountStatus{}, err
	}
	state, err := store.Read()
	if err != nil {
		return AccountStatus{}, err
	}
	if state.DefaultID == "" {
		return AccountStatus{State: "no_default_account"}, nil
	}
	account, err := state.Lookup(state.DefaultID)
	if err != nil {
		return AccountStatus{}, err
	}
	clientID := strings.ToLower(strings.TrimSpace(buildconfig.MicrosoftClientID))
	return AccountStatus{Account: &account, State: store.CredentialState(account, clientID)}, nil
}

func (e *Engine) AddOfflineAccount(ctx context.Context, name string) (Account, error) {
	account, err := accounts.Offline(name)
	if err != nil {
		return Account{}, err
	}
	store, err := accounts.Open()
	if err != nil {
		return Account{}, err
	}
	return account, store.Add(ctx, account, "")
}

func (e *Engine) UseAccount(ctx context.Context, selector string) (Account, error) {
	store, err := accounts.Open()
	if err != nil {
		return Account{}, err
	}
	return store.Use(ctx, selector)
}

func (e *Engine) RemoveAccount(ctx context.Context, selector string) (Account, error) {
	store, err := accounts.Open()
	if err != nil {
		return Account{}, err
	}
	return store.Remove(ctx, selector)
}

type SignInTask struct{ TaskHandle }

func (t SignInTask) Result() (Account, bool) { return taskResult[Account](t.TaskHandle) }
