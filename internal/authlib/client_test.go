package authlib

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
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
