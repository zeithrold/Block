package authlib

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/zeithrold/block/internal/accounts"
)

const (
	firstID  = "00112233445566778899aabbccddeeff"
	secondID = "10112233445566778899aabbccddeeff"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testClient(f roundTripFunc) *http.Client {
	return &http.Client{
		Transport:     f,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func TestDiscoveryLoginAndProfileBinding(t *testing.T) {
	var steps []string
	var clientToken string
	httpClient := testClient(func(req *http.Request) (*http.Response, error) {
		steps = append(steps, req.URL.Host+req.URL.Path)
		var content string
		header := make(http.Header)
		switch req.URL.Host + req.URL.Path {
		case "example.test/":
			if req.Method != http.MethodGet {
				t.Fatal("discovery site received an authentication request")
			}
			header.Set(locationHeader, "https://accounts.example.test/yggdrasil/")
		case "accounts.example.test/yggdrasil/":
			content = `{"meta":{"serverName":"Fixture"}}`
		case "accounts.example.test/yggdrasil/authserver/authenticate":
			var input struct {
				Username, Password, ClientToken string
			}
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			if input.Username != "fixture-user" || input.Password != "fixture-password" || input.ClientToken == "" {
				t.Fatal("unexpected authentication payload")
			}
			clientToken = input.ClientToken
			content = fmt.Sprintf(`{"accessToken":"unbound","clientToken":%q,"availableProfiles":[
				{"id":%q,"name":"Alex"},{"id":%q,"name":"Steve"}]}`, clientToken, firstID, secondID)
		case "accounts.example.test/yggdrasil/authserver/refresh":
			var input struct {
				tokens
				SelectedProfile Profile
			}
			if err := json.NewDecoder(req.Body).Decode(&input); err != nil {
				t.Fatal(err)
			}
			if input.Access != "unbound" || input.Client != clientToken || input.SelectedProfile.ID != secondID {
				t.Fatal("refresh did not bind the selected profile")
			}
			content = fmt.Sprintf(`{"accessToken":"bound","clientToken":%q,"selectedProfile":{"id":%q,"name":"Steve"}}`, clientToken, secondID)
		default:
			t.Fatalf("unexpected request %s", req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(strings.NewReader(content))}, nil
	})
	server, err := discover(t.Context(), "example.test", httpClient)
	if err != nil {
		t.Fatal(err)
	}
	if server.Root() != "https://accounts.example.test/yggdrasil/" {
		t.Fatalf("unexpected API root: %s", server.Root())
	}
	if server.Name() != "Fixture" {
		t.Fatalf("unexpected Authlib server name: %q", server.Name())
	}
	pending, err := server.Login(t.Context(), "fixture-user", "fixture-password")
	if err != nil || len(pending.Profiles()) != 2 {
		t.Fatalf("login failed: %v", err)
	}
	account, credential, err := pending.Bind(t.Context(), secondID)
	if err != nil || account.Name != "Steve" || account.PlayerID != secondID || account.Server != server.Root() {
		t.Fatalf("binding failed: %+v, %v", account, err)
	}
	var saved tokens
	if err := json.Unmarshal([]byte(credential), &saved); err != nil || saved.Access != "bound" || saved.Client != clientToken {
		t.Fatal("keyring payload did not contain the bound tokens")
	}
	if strings.Contains(credential, "fixture-password") || len(steps) != 4 {
		t.Fatal("unexpected credential payload or request count")
	}
}

func TestDiscoveryRejectsInsecureTarget(t *testing.T) {
	requests := 0
	httpClient := testClient(func(*http.Request) (*http.Response, error) {
		requests++
		header := make(http.Header)
		header.Set(locationHeader, "http://accounts.example.test")
		return &http.Response{StatusCode: http.StatusOK, Header: header, Body: http.NoBody}, nil
	})
	_, err := discover(context.Background(), "example.test", httpClient)
	if err == nil || requests != 1 {
		t.Fatalf("insecure discovery target: %v after %d requests", err, requests)
	}
}

func TestLoginDoesNotFollowRedirect(t *testing.T) {
	requests := 0
	httpClient := testClient(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.Method == http.MethodGet {
			return &http.Response{
				StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{"meta":{"serverName":"Fixture"}}`)),
			}, nil
		}
		header := make(http.Header)
		header.Set("Location", "https://another.example.test/")
		return &http.Response{StatusCode: http.StatusTemporaryRedirect, Header: header, Body: http.NoBody}, nil
	})
	server, err := discover(t.Context(), "example.test", httpClient)
	if err != nil {
		t.Fatal(err)
	}
	_, err = server.Login(t.Context(), "fixture-user", "fixture-password")
	if err == nil || requests != 2 {
		t.Fatalf("unexpected result: %v after %d requests", err, requests)
	}
}

func TestResumeValidExpiredAndMismatchedProfile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		profile string
	}{
		{name: "valid", status: http.StatusNoContent},
		{name: "expired", status: http.StatusForbidden, profile: firstID},
		{name: "different profile", status: http.StatusForbidden, profile: secondID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := httpsURL("https://example.test/api/")
			if err != nil {
				t.Fatal(err)
			}
			account, err := accounts.Authlib(firstID, "Alex", root.String())
			if err != nil {
				t.Fatal(err)
			}
			const saved = `{"accessToken":"old","clientToken":"same"}`
			calls := 0
			client := Client{root: *root, http: testClient(func(req *http.Request) (*http.Response, error) {
				calls++
				var secret tokens
				if err := json.NewDecoder(req.Body).Decode(&secret); err != nil || secret.Access != "old" || secret.Client != "same" {
					t.Fatal("request did not use the stored credential")
				}
				switch req.URL.Path {
				case "/api/authserver/validate":
					return &http.Response{StatusCode: tc.status, Body: http.NoBody}, nil
				case "/api/authserver/refresh":
					content := fmt.Sprintf(`{"accessToken":"new","clientToken":"same","selectedProfile":{"id":%q,"name":"Alex"}}`, tc.profile)
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(content))}, nil
				default:
					t.Fatalf("unexpected URL %s", req.URL)
					return nil, nil
				}
			})}
			access, replacement, err := client.resume(t.Context(), account, saved)
			switch tc.profile {
			case "":
				if err != nil || access != "old" || replacement != "" || calls != 1 {
					t.Fatalf("valid credential was not reused: %v", err)
				}
			case firstID:
				var rotated tokens
				if err != nil || access != "new" || json.Unmarshal([]byte(replacement), &rotated) != nil ||
					rotated.Access != "new" || rotated.Client != "same" || calls != 2 {
					t.Fatalf("refresh did not rotate the credential: %v", err)
				}
			default:
				if err == nil || access != "" || replacement != "" {
					t.Fatal("refresh accepted a different profile")
				}
			}
		})
	}
}
