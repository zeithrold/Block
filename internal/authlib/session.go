package authlib

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/zeithrold/block/internal/accounts"
)

func Resume(ctx context.Context, account accounts.Account, saved string) (string, string, error) {
	root, err := httpsURL(account.Server)
	if err != nil {
		return "", "", err
	}
	client := Client{root: *root, http: newHTTPClient()}
	return client.resume(ctx, account, saved)
}

func (c Client) resume(ctx context.Context, account accounts.Account, saved string) (string, string, error) {
	var session tokens
	if err := json.Unmarshal([]byte(saved), &session); err != nil || session.Access == "" || session.Client == "" {
		return "", "", errors.New("saved Authlib credentials are invalid; sign in again with block-cli auth add authlib")
	}
	data := map[string]any{"accessToken": session.Access, "clientToken": session.Client}
	resp, err := c.request(ctx, http.MethodPost, c.root.JoinPath("authserver", "validate"), data)
	if err != nil {
		return "", "", err
	}
	status := resp.StatusCode
	_ = resp.Body.Close()
	switch status {
	case http.StatusNoContent:
		return session.Access, "", nil
	case http.StatusForbidden, http.StatusUnauthorized:
		var result reply
		if err := c.post(ctx, "refresh", data, &result); err != nil {
			return "", "", fmt.Errorf("%w\nIf the session expired, sign in again with block-cli auth add authlib", err)
		}
		if result.Access == "" || result.Client != session.Client || result.Selected == nil ||
			!strings.EqualFold(result.Selected.ID, account.PlayerID) {
			return "", "", errors.New("the Authlib session did not match the selected Minecraft profile; sign in again")
		}
		renewal, err := json.Marshal(result.tokens) // #nosec G117 -- Serialized for the OS credential store.
		if err != nil {
			return "", "", errors.New("could not encode refreshed Authlib credentials")
		}
		return result.Access, string(renewal), nil
	default:
		return "", "", fmt.Errorf("validate Authlib session: server returned HTTP %d", status)
	}
}
