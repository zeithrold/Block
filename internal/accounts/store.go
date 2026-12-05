package accounts

import (
	"context"
	"crypto/md5" // #nosec G501 -- Minecraft offline identities require a version 3 UUID.
	"crypto/sha256"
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
	"github.com/zeithrold/block/internal/config"
	"github.com/zeithrold/block/internal/credential"
)

var playerName = regexp.MustCompile(`^[A-Za-z0-9_]{1,16}$`)

type Account struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	PlayerID string `json:"player_id"`
	Name     string `json:"name"`
	ClientID string `json:"client_id,omitempty"`
	Server   string `json:"server,omitempty"`
}

type State struct {
	Accounts  []Account `json:"accounts"`
	DefaultID string    `json:"default_account_id,omitempty"`
}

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

func Offline(name string) (Account, error) {
	if !playerName.MatchString(name) {
		return Account{}, errors.New("player name must contain 1–16 ASCII letters, digits, or underscores")
	}
	id := md5.Sum([]byte("OfflinePlayer:" + name)) // #nosec G401 -- Required by the offline UUID format.
	id[6] = (id[6] & 0x0f) | 0x30
	id[8] = (id[8] & 0x3f) | 0x80
	return newAccount("offline", hex.EncodeToString(id[:]), name, ""), nil
}

func Microsoft(id, name, clientID string) (Account, error) {
	account, err := onlineAccount("microsoft", id, name)
	account.ClientID = clientID
	return account, err
}

func Authlib(id, name, server string) (Account, error) {
	account, err := onlineAccount("authlib", id, name)
	if err != nil {
		return Account{}, err
	}
	if server == "" {
		return Account{}, errors.New("Authlib account requires an API root")
	}
	sum := sha256.Sum256([]byte(server))
	account.ID = "authlib:" + hex.EncodeToString(sum[:16]) + ":" + account.PlayerID
	account.Server = server
	return account, nil
}

func onlineAccount(provider, id, name string) (Account, error) {
	canonicalID, err := hex.DecodeString(id)
	if err != nil || len(canonicalID) != 16 || !playerName.MatchString(name) {
		return Account{}, errors.New("invalid Minecraft profile")
	}
	return newAccount(provider, hex.EncodeToString(canonicalID), name, ""), nil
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
		return Account{}, fmt.Errorf("account %q is ambiguous; use the account ID from block-cli auth list --json", selector)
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

func (s Store) Add(ctx context.Context, account Account, secret string) error {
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
		if secret == "" {
			return s.write(state)
		}
		return s.updateCredential(state, account, secret)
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
