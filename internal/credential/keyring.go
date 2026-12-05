package credential

import (
	"crypto/rand"
	"encoding/hex"
	"errors"

	"github.com/zalando/go-keyring"
)

const service = "block.credential"

var (
	ErrNotFound    = errors.New("saved credential is missing")
	ErrUnavailable = errors.New("system credential store is unavailable or locked")
)

type Store interface {
	Get(id string) (string, error)
	Set(id, value string) error
	Delete(id string) error
}

type Keyring struct{}

func (Keyring) Get(id string) (string, error) {
	value, err := keyring.Get(service, id)
	switch {
	case err == nil && value != "":
		return value, nil
	case err == nil || errors.Is(err, keyring.ErrNotFound):
		return "", ErrNotFound
	default:
		return "", ErrUnavailable
	}
}

func (Keyring) Set(id, value string) error {
	if err := keyring.Set(service, id, value); err != nil {
		return ErrUnavailable
	}
	return nil
}

func (Keyring) Delete(id string) error {
	if err := keyring.Delete(service, id); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return ErrUnavailable
	}
	return nil
}

func Probe(store Store) error {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return errors.New("could not prepare credential store check")
	}
	id := "probe:" + hex.EncodeToString(nonce[:])
	const fixture = "block credential store probe"
	if err := store.Set(id, fixture); err != nil {
		return err
	}
	value, readErr := store.Get(id)
	deleteErr := store.Delete(id)
	if readErr != nil || deleteErr != nil || value != fixture {
		return errors.New("system credential store did not pass its read/write check")
	}
	return nil
}
