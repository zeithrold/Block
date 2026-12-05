package microsoft

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

const testClientID = "00112233-4455-6677-8899-aabbccddeeff"

func TestBrowserCallbackVerifiesStateAndPKCE(t *testing.T) {
	client, err := New(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	challenge := make(chan string, 1)
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		sum := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if r.Form.Get("code") != "synthetic-code" ||
			!strings.HasSuffix(r.Form.Get("redirect_uri"), callbackPath) ||
			r.Form.Get("client_id") != testClientID ||
			base64.RawURLEncoding.EncodeToString(sum[:]) != <-challenge {
			t.Error("token exchange did not carry the expected PKCE authorization")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"access_token":"synthetic-access","refresh_token":"synthetic-refresh"}`)
	}))
	defer tokenServer.Close()
	client.oauth.Endpoint.TokenURL = tokenServer.URL
	client.openBrowser = func(address string) error {
		uri, err := url.Parse(address)
		if err != nil {
			return err
		}
		q := uri.Query()
		value := q.Get("code_challenge")
		if q.Get("code_challenge_method") != "S256" || value == "" {
			return fmt.Errorf("authorization URL did not request PKCE")
		}
		challenge <- value
		callback := q.Get("redirect_uri") + "?code=synthetic-code&state="
		for _, request := range []struct {
			state  string
			status int
		}{{"wrong-state", 400}, {q.Get("state"), 200}} {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, callback+url.QueryEscape(request.state), nil)
			if err != nil {
				return err
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return err
			}
			_ = resp.Body.Close()
			if resp.StatusCode != request.status {
				return fmt.Errorf("callback returned HTTP %d, expected %d", resp.StatusCode, request.status)
			}
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	token, err := client.Acquire(ctx, io.Discard, false)
	if err != nil {
		t.Fatal(err)
	}
	if token.RefreshToken != "synthetic-refresh" {
		t.Fatal("authorization did not return the fixture token")
	}
}

type minecraftTransport func(*http.Request) (*http.Response, error)

func (f minecraftTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMinecraftOwnershipAndProfile(t *testing.T) {
	client, err := New(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	entitled := true
	client.http.Transport = minecraftTransport(func(req *http.Request) (*http.Response, error) {
		var response string
		switch req.URL.Path {
		case "/user/authenticate", "/xsts/authorize":
			response = `{"Token":"synthetic-xbox","DisplayClaims":{"xui":[{"uhs":"synthetic-hash"}]}}`
		case "/authentication/login_with_xbox":
			response = `{"access_token":"synthetic-minecraft"}`
		case "/entitlements/mcstore":
			if req.Header.Get("Authorization") != "Bearer synthetic-minecraft" {
				t.Error("missing Minecraft bearer credential")
			}
			response = `{"items":[]}`
			if entitled {
				response = `{"items":[{"name":"game_minecraft"}]}`
			}
		case "/minecraft/profile":
			if !entitled {
				t.Error("profile should only be fetched after checking entitlement")
			}
			response = `{"id":"00112233445566778899aabbccddeeff","name":"Alex"}`
		default:
			return nil, fmt.Errorf("unexpected fixture request")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, nil
	})
	token := &oauth2.Token{AccessToken: "synthetic-access", RefreshToken: "synthetic-refresh"}
	account, err := client.MinecraftAccount(context.Background(), token)
	if err != nil || account.Name != "Alex" || account.ClientID != testClientID {
		t.Fatalf("profile resolution failed: %+v, %v", account, err)
	}
	entitled = false
	if _, err := client.MinecraftAccount(context.Background(), token); err == nil {
		t.Fatal("expected entitlement failure")
	}
}
