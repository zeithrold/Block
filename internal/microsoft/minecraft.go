package microsoft

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/zeithrold/block/internal/accounts"
	"golang.org/x/oauth2"
)

type xboxToken struct {
	Token         string
	DisplayClaims struct {
		XUI []struct {
			UserHash string `json:"uhs"`
		}
	}
}

func (token xboxToken) hash() (string, error) {
	if token.Token == "" || len(token.DisplayClaims.XUI) == 0 || token.DisplayClaims.XUI[0].UserHash == "" {
		return "", errors.New("incomplete identity returned by Xbox")
	}
	return token.DisplayClaims.XUI[0].UserHash, nil
}

func (c Client) MinecraftAccount(ctx context.Context, token *oauth2.Token) (accounts.Account, error) {
	if token.RefreshToken == "" || token.AccessToken == "" {
		return accounts.Account{}, errors.New("required OAuth tokens were missing from the Microsoft response")
	}

	var user xboxToken
	err := c.request(ctx, "Xbox authentication", "https://user.auth.xboxlive.com/user/authenticate", "", map[string]any{
		"Properties":   map[string]string{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + token.AccessToken},
		"RelyingParty": "http://auth.xboxlive.com",
		"TokenType":    "JWT",
	}, &user)
	if err != nil {
		return accounts.Account{}, err
	}
	userHash, err := user.hash()
	if err != nil {
		return accounts.Account{}, err
	}

	var xsts xboxToken
	err = c.request(ctx, "Xbox authorization", "https://xsts.auth.xboxlive.com/xsts/authorize", "", map[string]any{
		"Properties":   map[string]any{"SandboxId": "RETAIL", "UserTokens": []string{user.Token}},
		"RelyingParty": "rp://api.minecraftservices.com/",
		"TokenType":    "JWT",
	}, &xsts)
	if err != nil {
		return accounts.Account{}, err
	}
	if hash, err := xsts.hash(); err != nil || hash != userHash {
		return accounts.Account{}, errors.New("the Xbox identity did not match the sign-in")
	}

	var minecraft struct {
		AccessToken string `json:"access_token"`
	}
	err = c.request(ctx, "Minecraft authentication", "https://api.minecraftservices.com/authentication/login_with_xbox", "", map[string]string{
		"identityToken": "XBL3.0 x=" + userHash + ";" + xsts.Token,
	}, &minecraft)
	if err != nil {
		return accounts.Account{}, err
	}
	if minecraft.AccessToken == "" {
		return accounts.Account{}, errors.New("incomplete session returned by Minecraft")
	}

	var entitlements struct {
		Items []json.RawMessage
	}
	err = c.request(ctx, "Minecraft ownership", "https://api.minecraftservices.com/entitlements/mcstore", minecraft.AccessToken, nil, &entitlements)
	if err != nil {
		return accounts.Account{}, err
	}
	if len(entitlements.Items) == 0 {
		return accounts.Account{}, errors.New("this Microsoft account has no Minecraft entitlement")
	}

	var profile struct {
		ID, Name string
	}
	err = c.request(ctx, "Minecraft profile", "https://api.minecraftservices.com/minecraft/profile", minecraft.AccessToken, nil, &profile)
	if err != nil {
		return accounts.Account{}, err
	}
	return accounts.Microsoft(profile.ID, profile.Name, c.ClientID())
}

func (c Client) request(ctx context.Context, stage, endpoint, bearer string, body any, result any) error {
	method := http.MethodGet
	var input io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("%s: could not prepare request", stage)
		}
		input = bytes.NewReader(data)
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, input)
	if err != nil {
		return fmt.Errorf("%s: could not prepare request", stage)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	if stage == "Xbox authentication" || stage == "Xbox authorization" {
		req.Header.Set("x-xbl-contract-version", "1")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%s: request failed", stage)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: service returned HTTP %d", stage, resp.StatusCode)
	}
	const limit = 512 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, result) != nil {
		return fmt.Errorf("%s: invalid response", stage)
	}
	return nil
}
