package microsoft

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/zeithrold/block/internal/accounts"
	"golang.org/x/oauth2"
)

const (
	xboxAuthentication = "Xbox authentication"
	xboxAuthorization  = "Xbox authorization"
)

type xboxToken struct {
	Token         string
	DisplayClaims struct {
		XUI []struct {
			UserHash string `json:"uhs"`
			XUID     string `json:"xid"`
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

	session, err := c.GameSession(ctx, token.AccessToken)
	return session.Account, err
}

type GameSession struct {
	Account     accounts.Account
	AccessToken string
	XUID        string
}

func (c Client) GameSession(ctx context.Context, accessToken string) (GameSession, error) {
	var user xboxToken
	err := c.request(ctx, xboxAuthentication, "https://user.auth.xboxlive.com/user/authenticate", "", map[string]any{
		"Properties":   map[string]string{"AuthMethod": "RPS", "SiteName": "user.auth.xboxlive.com", "RpsTicket": "d=" + accessToken},
		"RelyingParty": "http://auth.xboxlive.com",
		"TokenType":    "JWT",
	}, &user)
	if err != nil {
		return GameSession{}, err
	}
	userHash, err := user.hash()
	if err != nil {
		return GameSession{}, err
	}

	var xsts xboxToken
	err = c.request(ctx, xboxAuthorization, "https://xsts.auth.xboxlive.com/xsts/authorize", "", map[string]any{
		"Properties":   map[string]any{"SandboxId": "RETAIL", "UserTokens": []string{user.Token}},
		"RelyingParty": "rp://api.minecraftservices.com/",
		"TokenType":    "JWT",
	}, &xsts)
	if err != nil {
		return GameSession{}, err
	}
	if hash, err := xsts.hash(); err != nil || hash != userHash {
		return GameSession{}, errors.New("the Xbox identity did not match the sign-in")
	}

	var minecraft struct {
		AccessToken string `json:"access_token"`
	}
	err = c.request(ctx, "Minecraft authentication", "https://api.minecraftservices.com/authentication/login_with_xbox", "", map[string]string{
		"identityToken": "XBL3.0 x=" + userHash + ";" + xsts.Token,
	}, &minecraft)
	if err != nil {
		return GameSession{}, err
	}
	if minecraft.AccessToken == "" {
		return GameSession{}, errors.New("incomplete session returned by Minecraft")
	}

	var entitlements struct {
		Items []struct{ Name string }
	}
	err = c.request(ctx, "Minecraft ownership", "https://api.minecraftservices.com/entitlements/mcstore", minecraft.AccessToken, nil, &entitlements)
	if err != nil {
		return GameSession{}, err
	}
	if entitlements.Items == nil {
		return GameSession{}, errors.New("entitlement response from Minecraft did not include items")
	}
	if !slices.ContainsFunc(entitlements.Items, func(item struct{ Name string }) bool { return item.Name == "game_minecraft" }) {
		return GameSession{}, failSignIn("We couldn't verify Minecraft: Java Edition access for this account", "Sign in with the Microsoft account that has access to Java Edition")
	}

	var profile struct {
		ID, Name string
	}
	err = c.request(ctx, "Minecraft profile", "https://api.minecraftservices.com/minecraft/profile", minecraft.AccessToken, nil, &profile)
	if err != nil {
		return GameSession{}, err
	}
	account, err := accounts.Microsoft(profile.ID, profile.Name, c.ClientID())
	if err != nil {
		return GameSession{}, err
	}
	return GameSession{Account: account, AccessToken: minecraft.AccessToken, XUID: xsts.DisplayClaims.XUI[0].XUID}, nil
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
	isXbox := stage == xboxAuthentication || stage == xboxAuthorization
	if isXbox {
		req.Header.Set("x-xbl-contract-version", "1")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return requestFailure(ctx, stage, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		if isXbox {
			return xboxFailure(stage, resp.StatusCode, resp.Body)
		}
		return serviceFailure(stage, resp.StatusCode)
	}
	const limit = 512 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return requestFailure(ctx, stage, err)
	}
	if len(data) > limit || json.Unmarshal(data, result) != nil {
		return fmt.Errorf("%s: invalid response", stage)
	}
	return nil
}
