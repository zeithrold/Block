package accounts

import (
	"crypto/md5" // #nosec G501 -- Minecraft offline identities require a version 3 UUID.
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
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
