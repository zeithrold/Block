package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"
	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/credential"
)

func TestAuthlibTaskPromptsAndSavesSelectedProfile(t *testing.T) {
	const serverURL = "https://auth.example.test/api/"
	profiles := []AuthlibProfile{
		{ID: "00112233445566778899aabbccddeeff", Name: "Alex"},
		{ID: "00112233445566778899aabbccddee11", Name: "Steve"},
	}
	encoded, err := json.Marshal(profiles)
	if err != nil {
		t.Fatal(err)
	}
	launcher := signInFixture(t, func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/api/":
			return signInFixtureReply(`{"meta":{"serverName":"Fixture Authlib"}}`), nil
		case "/api/authserver/authenticate":
			var body struct{ Username, Password, ClientToken string }
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return nil, err
			}
			if body.Username != "fixture-user" || body.Password != "fixture-password" {
				return nil, errors.New("unexpected fixture credentials")
			}
			return signInFixtureReply(fmt.Sprintf(`{"accessToken":"fixture-unbound","clientToken":%q,"availableProfiles":%s}`, body.ClientToken, encoded)), nil
		case "/api/authserver/refresh":
			var body struct {
				ClientToken     string
				SelectedProfile AuthlibProfile
			}
			if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
				return nil, err
			}
			if body.SelectedProfile != profiles[1] {
				return nil, errors.New("wrong profile was selected")
			}
			return signInFixtureReply(fmt.Sprintf(`{"accessToken":"fixture-bound","clientToken":%q,"selectedProfile":{"id":%q,"name":"Steve"}}`, body.ClientToken, profiles[1].ID)), nil
		default:
			return nil, fmt.Errorf("unexpected fixture request %s", req.URL.Path)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sub := launcher.Subscribe()
	defer sub.Close()
	task, err := launcher.StartAuthlibSignIn(ctx, serverURL)
	if err != nil {
		t.Fatal(err)
	}
	first := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if request, ok := task.CredentialsRequest(first); !ok || request.ServerName != "Fixture Authlib" || request.ServerURL != serverURL {
		t.Fatalf("unexpected credentials request %+v", request)
	}
	if err := task.SelectProfile(first, profiles[1].ID); !errors.Is(err, ErrInputNotPending) {
		t.Fatalf("a profile response passed the credentials prompt %v", err)
	}
	if err := task.ProvideCredentials(first, " fixture-user ", "fixture-password"); err != nil {
		t.Fatal(err)
	}
	second := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	request, ok := task.ProfileRequest(second)
	if !ok || len(request.Profiles) != 2 || request.Profiles[1] != profiles[1] || first == second {
		t.Fatalf("unexpected profile request %+v", request)
	}
	if err := task.SelectProfile(second, profiles[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	account, ok := task.Result()
	if !ok || account.Name != "Steve" || account.PlayerID != profiles[1].ID || account.Provider != "authlib" {
		t.Fatalf("unexpected signed-in account %+v", account)
	}
	if status, err := launcher.DefaultAccountStatus(); err != nil || status.State != "credentials_saved" || status.Account == nil || *status.Account != account {
		t.Fatalf("unexpected account status %+v, %v", status, err)
	}
	secret, err := (credential.Keyring{}).Get(account.ID)
	if err != nil || !strings.Contains(secret, "fixture-bound") {
		t.Fatalf("bound credential was not stored: %v", err)
	}
}

func TestMicrosoftDeviceTaskPromptsAndStoresRefreshToken(t *testing.T) {
	old := buildconfig.MicrosoftClientID
	buildconfig.MicrosoftClientID = "00112233-4455-6677-8899-aabbccddeeff"
	t.Cleanup(func() { buildconfig.MicrosoftClientID = old })
	launcher := signInFixture(t, func(req *http.Request) (*http.Response, error) {
		var body string
		switch req.URL.Path {
		case "/consumers/oauth2/v2.0/devicecode":
			body = `{"device_code":"synthetic-device","user_code":"TEST-CODE","verification_uri":"https://www.microsoft.com/link","expires_in":180,"interval":1}`
		case "/consumers/oauth2/v2.0/token":
			body = `{"access_token":"synthetic-access","refresh_token":"synthetic-renewal","token_type":"Bearer"}`
		case "/user/authenticate", "/xsts/authorize":
			body = `{"Token":"synthetic-xbox","DisplayClaims":{"xui":[{"uhs":"synthetic-hash"}]}}`
		case "/authentication/login_with_xbox":
			body = `{"access_token":"synthetic-minecraft"}`
		case "/entitlements/mcstore":
			body = `{"items":[{"name":"game_minecraft"}]}`
		case "/minecraft/profile":
			body = `{"id":"00112233445566778899aabbccddeeff","name":"Alex"}`
		default:
			return nil, fmt.Errorf("unexpected fixture request %s", req.URL.Path)
		}
		return signInFixtureReply(body), nil
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sub := launcher.Subscribe()
	defer sub.Close()
	task, err := launcher.StartMicrosoftSignIn(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	id := nextSignInRequest(t, ctx, sub, task.TaskHandle)
	if request, ok := task.Authorization(id); !ok || request.URL != "https://www.microsoft.com/link" || request.UserCode != "TEST-CODE" {
		t.Fatalf("unexpected Microsoft authorization request %+v", request)
	}
	if err := task.AcknowledgeAuthorization(id); err != nil {
		t.Fatal(err)
	}
	if err := task.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	account, ok := task.Result()
	if !ok || account.Name != "Alex" || account.Provider != "microsoft" {
		t.Fatalf("unexpected signed-in account %+v", account)
	}
	secret, err := (credential.Keyring{}).Get(account.ID)
	if err != nil || secret != "synthetic-renewal" {
		t.Fatalf("refresh credential was not stored: %v", err)
	}
}

func nextSignInRequest(t *testing.T, ctx context.Context, sub *Subscription, task TaskHandle) InputRequestID {
	t.Helper()
	for {
		snapshot := task.Snapshot()
		if snapshot.State == TaskWaitingForInput && snapshot.InputID != 0 {
			return snapshot.InputID
		}
		if snapshot.State.Done() {
			t.Fatalf("sign-in did not request input %+v", snapshot)
		}
		if _, err := sub.Next(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

func signInFixture(t *testing.T, transport importTransport) *Engine {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("AppData", home)
	keyring.MockInit()
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = transport
	launcher := New("")
	t.Cleanup(launcher.Close)
	return launcher
}

func signInFixtureReply(body string) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}
