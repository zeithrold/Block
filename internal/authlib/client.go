// Package authlib signs in to authlib-injector compatible Yggdrasil servers.
package authlib

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zeithrold/block/internal/accounts"
)

const locationHeader = "X-Authlib-Injector-API-Location"

type Client struct {
	root url.URL
	name string
	http *http.Client
}

type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type tokens struct {
	Access string `json:"accessToken"`
	Client string `json:"clientToken"`
}

type reply struct {
	tokens
	Selected  *Profile  `json:"selectedProfile"`
	Available []Profile `json:"availableProfiles"`
}

type PendingLogin struct {
	client   Client
	session  tokens
	profiles []Profile
	bound    bool
}

func Discover(ctx context.Context, address string) (Client, error) {
	return discover(ctx, address, newHTTPClient())
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout:       20 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func discover(ctx context.Context, address string, httpClient *http.Client) (Client, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	target, err := httpsURL(address)
	if err != nil {
		return Client{}, err
	}

	seen := make(map[string]bool)
	for range 6 {
		if seen[target.String()] {
			return Client{}, errors.New("redirect loop while discovering the Authlib API")
		}
		seen[target.String()] = true
		client := Client{root: *target, http: httpClient}
		resp, err := client.request(ctx, http.MethodGet, target, nil)
		if err != nil {
			return Client{}, err
		}
		hint := resp.Header.Get(locationHeader)
		redirect := resp.StatusCode >= 300 && resp.StatusCode < 400
		if redirect {
			hint = resp.Header.Get("Location")
		}
		if hint != "" {
			next, err := target.Parse(hint)
			if err != nil {
				_ = resp.Body.Close()
				return Client{}, errors.New("invalid URL returned during Authlib discovery")
			}
			next, err = httpsURL(next.String())
			if err != nil {
				_ = resp.Body.Close()
				return Client{}, err
			}
			if redirect || next.String() != target.String() {
				_ = resp.Body.Close()
				target = next
				continue
			}
		}
		var metadata struct {
			Meta *struct {
				ServerName string `json:"serverName"`
			} `json:"meta"`
		}
		err = decode(resp, "discover Authlib API", &metadata)
		_ = resp.Body.Close()
		if err != nil {
			return Client{}, err
		}
		if metadata.Meta == nil || strings.TrimSpace(metadata.Meta.ServerName) == "" {
			return Client{}, errors.New("the URL did not return Authlib API metadata")
		}
		client.name = strings.TrimSpace(metadata.Meta.ServerName)
		if !strings.HasSuffix(client.root.Path, "/") {
			client.root.Path += "/"
			if client.root.RawPath != "" {
				client.root.RawPath += "/"
			}
		}
		return client, nil
	}
	return Client{}, errors.New("too many redirects while discovering the Authlib API")
}

func httpsURL(address string) (*url.URL, error) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.Opaque != "" {
		return nil, errors.New("use an HTTPS URL without user info, query, or fragment for Authlib")
	}
	parsed.Host = strings.TrimSuffix(strings.ToLower(parsed.Host), ":443")
	if parsed.Path == "" {
		parsed.Path = "/"
	}
	return parsed, nil
}

func (c Client) Root() string {
	return c.root.String()
}

func (c Client) Name() string {
	return c.name
}

func (c Client) Login(ctx context.Context, username, password string) (PendingLogin, error) {
	if strings.TrimSpace(username) == "" || len(username) > 254 || len(password) == 0 || len(password) > 4096 {
		return PendingLogin{}, errors.New("provide a valid username and password for Authlib")
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return PendingLogin{}, errors.New("could not prepare Authlib sign-in")
	}
	clientToken := hex.EncodeToString(nonce[:])
	var result reply
	err := c.post(ctx, "authenticate", map[string]any{
		"username": username, "password": password, "clientToken": clientToken,
		"requestUser": true, "agent": map[string]any{"name": "Minecraft", "version": 1},
	}, &result)
	if err != nil {
		return PendingLogin{}, err
	}
	if result.Access == "" || result.Client != clientToken {
		return PendingLogin{}, errors.New("invalid session tokens returned by Authlib")
	}
	profiles := result.Available
	if result.Selected != nil {
		profiles = []Profile{*result.Selected}
	}
	if len(profiles) == 0 {
		return PendingLogin{}, errors.New("the Authlib account has no Minecraft profiles")
	}
	seen := make(map[string]bool)
	for i, profile := range profiles {
		account, err := accounts.Authlib(profile.ID, profile.Name, c.Root())
		if err != nil || seen[account.PlayerID] {
			return PendingLogin{}, errors.New("invalid or duplicate profile returned by Authlib")
		}
		profiles[i].ID = account.PlayerID
		seen[account.PlayerID] = true
	}
	return PendingLogin{client: c, session: result.tokens, profiles: profiles, bound: result.Selected != nil}, nil
}

func (p PendingLogin) Profiles() []Profile {
	return append([]Profile(nil), p.profiles...)
}

func (p PendingLogin) Bind(ctx context.Context, id string) (accounts.Account, string, error) {
	var selected Profile
	for _, profile := range p.profiles {
		if profile.ID == id {
			selected = profile
			break
		}
	}
	if selected.ID == "" {
		return accounts.Account{}, "", errors.New("choose a profile from this Authlib sign-in")
	}
	session := p.session
	if !p.bound {
		var result reply
		err := p.client.post(ctx, "refresh", map[string]any{
			"accessToken": session.Access, "clientToken": session.Client,
			"selectedProfile": selected, "requestUser": true,
		}, &result)
		if err != nil {
			return accounts.Account{}, "", err
		}
		if result.Access == "" || result.Client != session.Client || result.Selected == nil ||
			!strings.EqualFold(result.Selected.ID, selected.ID) {
			return accounts.Account{}, "", errors.New("profile or token did not match the Authlib sign-in")
		}
		selected, session = *result.Selected, result.tokens
	}
	account, err := accounts.Authlib(selected.ID, selected.Name, p.client.Root())
	if err != nil {
		return accounts.Account{}, "", err
	}
	value, err := json.Marshal(session) // #nosec G117 -- Serialized for the OS credential store.
	if err != nil {
		return accounts.Account{}, "", errors.New("could not encode Authlib credentials")
	}
	return account, string(value), nil
}

func (c Client) post(ctx context.Context, operation string, data map[string]any, result *reply) error {
	target := c.root.JoinPath("authserver", operation)
	resp, err := c.request(ctx, http.MethodPost, target, data)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	return decode(resp, "Authlib "+operation, result)
}

func (c Client) request(ctx context.Context, method string, target *url.URL, data map[string]any) (*http.Response, error) {
	var body io.Reader
	if data != nil {
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, errors.New("could not prepare Authlib request")
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, errors.New("could not prepare Authlib request")
	}
	req.Header.Set("Accept", "application/json")
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("request to the Authlib server failed")
	}
	return resp, nil
}

func decode(resp *http.Response, stage string, result any) error {
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: server returned HTTP %d", stage, resp.StatusCode)
	}
	const limit = 512 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, result) != nil {
		return fmt.Errorf("%s: invalid response", stage)
	}
	return nil
}
