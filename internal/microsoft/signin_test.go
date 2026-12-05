package microsoft

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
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
	t.Run("automatic browser", func(t *testing.T) { testBrowserCallback(t, false) })
	t.Run("manual after launch failure", func(t *testing.T) { testBrowserCallback(t, true) })
}

func testBrowserCallback(t *testing.T, launchFails bool) {
	t.Helper()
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
	var output strings.Builder
	client.openBrowser = func(address string) error {
		if !strings.Contains(output.String(), address) {
			t.Error("authorization URL should be available before opening a browser")
		}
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
		if launchFails {
			return errors.New("synthetic browser failure")
		}
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	token, err := client.Acquire(ctx, &output, false)
	if err != nil {
		t.Fatal(err)
	}
	if token.RefreshToken != "synthetic-refresh" {
		t.Fatal("authorization did not return the fixture token")
	}
	if strings.Contains(output.String(), "Open the link above manually.") != launchFails {
		t.Fatal("manual browser instructions did not match the launch result")
	}
}

type minecraftTransport func(*http.Request) (*http.Response, error)

func (f minecraftTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMinecraftOwnershipAndProfile(t *testing.T) {
	client, err := New(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	ownership := `{"items":[{"name":"game_minecraft"}]}`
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
			response = ownership
		case "/minecraft/profile":
			if !strings.Contains(ownership, "game_minecraft") {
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
	for _, tc := range []struct {
		response, want string
	}{
		{`{"items":[]}`, "We couldn't verify Minecraft: Java Edition access"},
		{`{"items":[{"name":"other_game"}]}`, "We couldn't verify Minecraft: Java Edition access"},
		{`{}`, "response from Minecraft did not include items"},
	} {
		ownership = tc.response
		_, err := client.MinecraftAccount(t.Context(), token)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("response %s: got %v, want %q", tc.response, err, tc.want)
		}
	}
}

func TestRefreshUsesAndRotatesSavedCredential(t *testing.T) {
	client, err := New(testClientID)
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport = minecraftTransport(func(req *http.Request) (*http.Response, error) {
		if err := req.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if req.URL.String() != client.oauth.Endpoint.TokenURL || req.PostForm.Get("grant_type") != "refresh_token" ||
			req.PostForm.Get("refresh_token") != "saved-renewal" || req.PostForm.Get("client_id") != testClientID {
			t.Fatal("unexpected OAuth refresh request")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"access_token":"new-access","refresh_token":"new-renewal","expires_in":3600}`)),
		}, nil
	})
	access, renewal, err := client.Refresh(t.Context(), "saved-renewal")
	if err != nil || access != "new-access" || renewal != "new-renewal" {
		t.Fatalf("unexpected refresh result: %v", err)
	}
}
