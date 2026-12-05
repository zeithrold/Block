package accounts

import (
	"context"
	"crypto/md5" // Mojang's offline UUID format uses a version 3 UUID.
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/zalando/go-keyring"
)

const credentialService = "dev.block.launcher.microsoft"

var playerName = regexp.MustCompile(`^[A-Za-z0-9_]{1,16}$`)

type Account struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	ClientID string `json:"client_id,omitempty"`
}

type State struct {
	Accounts  []Account `json:"accounts"`
	DefaultID string    `json:"default_account_id,omitempty"`
}

type Store struct {
	path    string
	keyring credentialStore
}

type credentialStore interface {
	Get(string, string) (string, error)
	Set(string, string, string) error
	Delete(string, string) error
}

type systemKeyring struct{}

func (systemKeyring) Get(service, id string) (string, error) { return keyring.Get(service, id) }
func (systemKeyring) Set(service, id, value string) error    { return keyring.Set(service, id, value) }
func (systemKeyring) Delete(service, id string) error        { return keyring.Delete(service, id) }

func Open() (Store, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return Store{}, fmt.Errorf("find account directory: %w", err)
	}
	return Store{path: filepath.Join(dir, "block", "accounts.json"), keyring: systemKeyring{}}, nil
}

func Offline(name string) (Account, error) {
	if !playerName.MatchString(name) {
		return Account{}, errors.New("player name must contain 1–16 ASCII letters, digits, or underscores")
	}
	id := md5.Sum([]byte("OfflinePlayer:" + name))
	id[6] = (id[6] & 0x0f) | 0x30
	id[8] = (id[8] & 0x3f) | 0x80
	return newAccount("offline", hex.EncodeToString(id[:]), name, ""), nil
}

func Microsoft(id, name, clientID string) (Account, error) {
	canonicalID, err := hex.DecodeString(id)
	if err != nil || len(canonicalID) != 16 || !playerName.MatchString(name) {
		return Account{}, errors.New("invalid Minecraft profile")
	}
	return newAccount("microsoft", hex.EncodeToString(canonicalID), name, clientID), nil
}

func newAccount(provider, id, name, clientID string) Account {
	return Account{ID: provider + ":" + id, Provider: provider, PlayerID: id, Name: name, ClientID: clientID}
}

func (s State) Lookup(selector string) (Account, error) {
	var matches []Account
	for _, account := range s.Accounts {
		if strings.EqualFold(account.ID, selector) {
			return account, nil
		}
		if strings.EqualFold(account.Name, selector) || strings.EqualFold(account.PlayerID, selector) {
			matches = append(matches, account)
		}
	}
	switch len(matches) {
	case 0:
		return Account{}, fmt.Errorf("account %q does not exist", selector)
	case 1:
		return matches[0], nil
	default:
		return Account{}, fmt.Errorf("account %q is ambiguous; use the account ID from block auth list", selector)
	}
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

func (s Store) Add(ctx context.Context, account Account, refreshToken string) error {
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
		if refreshToken == "" {
			return s.write(state)
		}
		return s.updateCredential(state, account, refreshToken)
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
		if account.Provider == "microsoft" {
			return s.updateCredential(state, account, "")
		}
		return s.write(state)
	})
	return account, err
}

func (s Store) ProbeCredentials() error {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return errors.New("could not prepare credential store check")
	}
	id := "probe:" + hex.EncodeToString(nonce[:])
	if err := s.keyring.Set(credentialService, id, "block credential store probe"); err != nil {
		return errors.New("system credential store is unavailable or locked")
	}
	value, err := s.keyring.Get(credentialService, id)
	cleanupErr := s.keyring.Delete(credentialService, id)
	if err != nil || cleanupErr != nil || value != "block credential store probe" {
		return errors.New("system credential store did not pass its read/write check")
	}
	return nil
}

func (s Store) CredentialState(account Account, clientID string) string {
	if account.Provider == "offline" {
		return "offline"
	}
	if clientID == "" {
		return "client_id_missing"
	}
	if account.ClientID != clientID {
		return "reauthentication_required"
	}
	value, err := s.keyring.Get(credentialService, account.ID)
	switch {
	case errors.Is(err, keyring.ErrNotFound), err == nil && value == "":
		return "credentials_missing"
	case err != nil:
		return "credential_store_unavailable"
	default:
		return "credentials_saved"
	}
}

func (s Store) updateCredential(state State, account Account, value string) error {
	old, err := s.keyring.Get(credentialService, account.ID)
	hadEntry := err == nil
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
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
		if err := s.keyring.Delete(credentialService, id); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			return errors.New("could not remove the saved credential")
		}
	} else if err := s.keyring.Set(credentialService, id, value); err != nil {
		return errors.New("could not save the credential in the system credential store")
	}
	return nil
}

func (s Store) withLock(ctx context.Context, change func(State) error) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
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
	defer lock.Close()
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
	defer os.Remove(file.Name())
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
