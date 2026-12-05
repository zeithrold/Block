package microsoft

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/oauth2"
)

func TestAuthenticationRequestErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"timeout", context.DeadlineExceeded, "timed out"},
		{"DNS", &net.DNSError{Err: "synthetic-private-detail"}, "could not resolve the service hostname"},
		{"TLS", &tls.CertificateVerificationError{Err: errors.New("synthetic-private-detail")}, "could not verify the service's TLS certificate"},
		{"connection", errors.New("synthetic-private-detail"), "connection failed"},
		{"canceled", context.Canceled, "context canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := New(testClientID)
			if err != nil {
				t.Fatal(err)
			}
			client.http.Transport = minecraftTransport(func(*http.Request) (*http.Response, error) {
				return nil, tc.err
			})
			err = client.request(t.Context(), xboxAuthorization, "https://xsts.auth.xboxlive.com/xsts/authorize", "", nil, new(xboxToken))
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "synthetic-private-detail") {
				t.Errorf("Xbox request: got %v, want %q without internal details", err, tc.want)
			}
			err = oauthError(t.Context(), "Microsoft code exchange", &url.Error{Op: "Post", URL: "https://example.invalid", Err: tc.err})
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "synthetic-private-detail") {
				t.Errorf("OAuth request: got %v, want %q without internal details", err, tc.want)
			}
		})
	}
}

func TestAuthenticationServiceErrors(t *testing.T) {
	for _, tc := range []struct {
		name, stage, want string
		status            int
		code              uint32
	}{
		{"parental restriction", xboxAuthorization, "Xbox family settings restrict sign-in for this account", 401, 0x8015DC05},
		{"child not in family", xboxAuthorization, "must join an Xbox family group", 401, 0x8015DC0E},
		{"Xbox enforcement", xboxAuthorization, "this Xbox account is suspended", 401, 0x8015DC03},
		{"Xbox outage code", xboxAuthorization, "Xbox sign-in is temporarily unavailable", 401, 0x8015DC31},
		{"unknown Xbox code", xboxAuthorization, "was denied (HTTP 401, XErr 0x8000FFFF)", 401, 0x8000FFFF},
		{"no Xbox code", xboxAuthorization, "service returned HTTP 401", 401, 0},
		{"Minecraft forbidden", "Minecraft authentication", "service returned HTTP 403", 403, 0x8015DC03},
		{"Minecraft unavailable", "Minecraft ownership", "service unavailable (HTTP 503)", 503, 0},
		{"rate limit", xboxAuthorization, "too many requests (HTTP 429)", 429, 0x8015DC03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := New(testClientID)
			if err != nil {
				t.Fatal(err)
			}
			client.http.Transport = minecraftTransport(func(*http.Request) (*http.Response, error) {
				body := fmt.Sprintf(`{"XErr":%d,"Message":"synthetic-private-detail"}`, tc.code)
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			err = client.request(t.Context(), tc.stage, "https://example.invalid", "", nil, new(xboxToken))
			if err == nil || !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "synthetic-private-detail") {
				t.Fatalf("got %v, want %q without internal details", err, tc.want)
			}
		})
	}
	err := oauthError(t.Context(), "Microsoft code exchange", &oauth2.RetrieveError{
		Response: &http.Response{StatusCode: http.StatusBadGateway},
		Body:     []byte("synthetic-private-detail"),
	})
	if err == nil || !strings.Contains(err.Error(), "service unavailable (HTTP 502)") || strings.Contains(err.Error(), "synthetic-private-detail") {
		t.Errorf("unexpected Microsoft OAuth 502 error: %v", err)
	}
}
