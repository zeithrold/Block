package accounts

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zalando/go-keyring"
)

type memoryKeyring map[string]string

func (k memoryKeyring) Get(_, id string) (string, error) {
	value, ok := k[id]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return value, nil
}
func (k memoryKeyring) Set(_, id, value string) error { k[id] = value; return nil }
func (k memoryKeyring) Delete(_, id string) error     { delete(k, id); return nil }

func TestAccountLifecycle(t *testing.T) {
	ctx := context.Background()
	keys := memoryKeyring{}
	store := Store{path: filepath.Join(t.TempDir(), "accounts.json"), keyring: keys}
	offline, err := Offline("Notch")
	if err != nil {
		t.Fatal(err)
	}
	if offline.PlayerID != "b50ad385829d3141a2167e7d7539ba7f" {
		t.Fatalf("unexpected offline UUID: %s", offline.PlayerID)
	}
	microsoft, err := Microsoft("00112233445566778899aabbccddeeff", "Notch", "app-id")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Add(ctx, offline, ""); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(ctx, microsoft, "synthetic-refresh-token"); err != nil {
		t.Fatal(err)
	}
	state, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	if state.DefaultID != offline.ID || len(state.Accounts) != 2 {
		t.Fatalf("unexpected saved accounts: %+v", state)
	}
	if _, err := state.Lookup("Notch"); err == nil {
		t.Fatal("expected an ambiguous selector")
	}
	if _, err := store.Use(ctx, microsoft.ID); err != nil {
		t.Fatal(err)
	}
	if got := store.CredentialState(microsoft, "new-app-id"); got != "reauthentication_required" {
		t.Fatalf("credential state = %q", got)
	}
	data, err := os.ReadFile(store.path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "synthetic-refresh-token") {
		t.Fatal("refresh token was written to the accounts file")
	}
	if _, err := store.Remove(ctx, microsoft.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := keys.Get(credentialService, microsoft.ID); !errors.Is(err, keyring.ErrNotFound) {
		t.Fatal("Microsoft credential was not removed")
	}
	state, err = store.Read()
	if err != nil || state.DefaultID != "" || len(state.Accounts) != 1 {
		t.Fatalf("unexpected state after removal: %+v, %v", state, err)
	}
}

func TestConcurrentOfflineAdd(t *testing.T) {
	store := Store{path: filepath.Join(t.TempDir(), "accounts.json")}
	var wg sync.WaitGroup
	for _, name := range []string{"Alex", "Steve", "Sunny", "Noor"} {
		wg.Go(func() {
			account, err := Offline(name)
			if err != nil {
				t.Error(err)
				return
			}
			if err := store.Add(context.Background(), account, ""); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	state, err := store.Read()
	if err != nil || len(state.Accounts) != 4 {
		t.Fatalf("concurrent writes lost an account: %+v, %v", state, err)
	}
}
