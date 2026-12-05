package accounts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"github.com/zeithrold/block/internal/config"
	"github.com/zeithrold/block/internal/credential"
)

type Store struct {
	path    string
	keyring credential.Store
}

func Open() (Store, error) {
	dir, err := config.UserDir()
	if err != nil {
		return Store{}, err
	}
	return Store{path: filepath.Join(dir, "accounts.json"), keyring: credential.Keyring{}}, nil
}

func (s Store) Read() (State, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return State{Accounts: []Account{}}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read accounts: %w", err)
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("decode accounts: %w", err)
	}
	if state.Accounts == nil {
		state.Accounts = []Account{}
	}
	return state, nil
}

func (s Store) Add(ctx context.Context, account Account, secret string) error {
	return s.AddWithCommit(ctx, account, secret, func(write func() error) error { return write() })
}

// AddWithCommit stages the account while holding its lock before publishing the
// credential and account record through commit.
func (s Store) AddWithCommit(ctx context.Context, account Account, secret string, commit func(func() error) error) error {
	if account.Provider == "offline" && secret != "" {
		return errors.New("offline accounts do not accept credentials")
	}
	if account.Provider != "offline" && secret == "" {
		return errors.New("online accounts require a credential")
	}
	return s.withLock(ctx, func(state State) error {
		updated := false
		for i, existing := range state.Accounts {
			if existing.ID == account.ID {
				state.Accounts[i] = account
				updated = true
				break
			}
		}
		if !updated {
			state.Accounts = append(state.Accounts, account)
		}
		if state.DefaultID == "" {
			state.DefaultID = account.ID
		}
		return commit(func() error {
			if secret == "" {
				return s.write(state)
			}
			return s.updateCredential(state, account, secret)
		})
	})
}

func (s Store) Use(ctx context.Context, selector string) (Account, error) {
	var account Account
	err := s.withLock(ctx, func(state State) error {
		var err error
		account, err = state.Lookup(selector)
		if err != nil {
			return err
		}
		state.DefaultID = account.ID
		return s.write(state)
	})
	return account, err
}

func (s Store) Remove(ctx context.Context, selector string) (Account, error) {
	var account Account
	err := s.withLock(ctx, func(state State) error {
		var err error
		account, err = state.Lookup(selector)
		if err != nil {
			return err
		}
		for i, candidate := range state.Accounts {
			if candidate.ID == account.ID {
				state.Accounts = append(state.Accounts[:i], state.Accounts[i+1:]...)
				break
			}
		}
		if state.DefaultID == account.ID {
			state.DefaultID = ""
		}
		if account.Provider != "offline" {
			return s.updateCredential(state, account, "")
		}
		return s.write(state)
	})
	return account, err
}

// RefreshCredential serializes use of saved credentials with sign-in, removal and other launches.
func (s Store) RefreshCredential(ctx context.Context, account Account, refresh func(string) (access, replacement string, err error)) (string, error) {
	var access string
	err := s.withLock(ctx, func(state State) error {
		current, err := state.Lookup(account.ID)
		if err != nil || current != account {
			return errors.New("the account changed while preparing to launch; select the account again")
		}
		secret, err := s.keyring.Get(account.ID)
		if err != nil {
			return err
		}
		var replacement string
		access, replacement, err = refresh(secret)
		if err != nil || replacement == "" || replacement == secret {
			return err
		}
		return s.setCredential(account.ID, replacement)
	})
	if err != nil {
		return "", err
	}
	return access, nil
}

func (s Store) ProbeCredentials() error {
	return credential.Probe(s.keyring)
}

func (s Store) CredentialState(account Account, clientID string) string {
	if account.Provider == "offline" {
		return "offline"
	}
	if account.Provider == "microsoft" {
		if clientID == "" {
			return "client_id_missing"
		}
		if account.ClientID != clientID {
			return "reauthentication_required"
		}
	}
	value, err := s.keyring.Get(account.ID)
	switch {
	case errors.Is(err, credential.ErrNotFound), err == nil && value == "":
		return "credentials_missing"
	case err != nil:
		return "credential_store_unavailable"
	default:
		return "credentials_saved"
	}
}

func (s Store) updateCredential(state State, account Account, value string) error {
	old, err := s.keyring.Get(account.ID)
	hadEntry := err == nil
	if err != nil && !errors.Is(err, credential.ErrNotFound) {
		return errors.New("system credential store is unavailable or locked")
	}
	if err := s.setCredential(account.ID, value); err != nil {
		return err
	}
	if err := s.write(state); err != nil {
		if !hadEntry {
			old = ""
		}
		return errors.Join(err, s.setCredential(account.ID, old))
	}
	return nil
}

func (s Store) setCredential(id, value string) error {
	if value == "" {
		if err := s.keyring.Delete(id); err != nil && !errors.Is(err, credential.ErrNotFound) {
			return errors.New("could not remove the saved credential")
		}
	} else if err := s.keyring.Set(id, value); err != nil {
		return errors.New("could not save the credential in the system credential store")
	}
	return nil
}

func (s Store) withLock(ctx context.Context, change func(State) error) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create account directory: %w", err)
	}
	lock := flock.New(s.path + ".lock")
	locked, err := lock.TryLockContext(ctx, 50*time.Millisecond)
	if err != nil {
		return fmt.Errorf("lock account store: %w", err)
	}
	if !locked {
		return errors.New("could not lock the account store")
	}
	defer func() { _ = lock.Close() }()
	state, err := s.Read()
	if err != nil {
		return err
	}
	return change(state)
}

func (s Store) write(state State) error {
	file, err := os.CreateTemp(filepath.Dir(s.path), "accounts-*.tmp")
	if err != nil {
		return fmt.Errorf("prepare accounts file: %w", err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	err = enc.Encode(state)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("write accounts: %w", err)
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return fmt.Errorf("replace accounts file: %w", err)
	}
	return nil
}
