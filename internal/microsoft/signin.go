package microsoft

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pkg/browser"
	"github.com/zeithrold/block/internal/buildconfig"
	"golang.org/x/oauth2"
)

const (
	oauthBase    = "https://login.microsoftonline.com/consumers/oauth2/v2.0"
	callbackPath = "/block/callback"
)

type Client struct {
	oauth       oauth2.Config
	http        *http.Client
	openBrowser func(string) error
}

func New(clientID string) (Client, error) {
	if clientID == "" {
		return Client{}, errors.New("this build has no Microsoft Client ID")
	}
	if !buildconfig.ValidMicrosoftClientID(clientID) {
		return Client{}, errors.New("invalid Microsoft Client ID")
	}
	return Client{
		oauth: oauth2.Config{
			ClientID: strings.ToLower(clientID),
			Scopes:   []string{"XboxLive.signin", "XboxLive.offline_access"},
			Endpoint: oauth2.Endpoint{
				AuthURL:       oauthBase + "/authorize",
				TokenURL:      oauthBase + "/token",
				DeviceAuthURL: oauthBase + "/devicecode",
				AuthStyle:     oauth2.AuthStyleInParams,
			},
		},
		openBrowser: browser.OpenURL,
		http: &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c Client) ClientID() string {
	return c.oauth.ClientID
}

func (c Client) Refresh(ctx context.Context, renewal string) (string, string, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, c.http)
	token, err := c.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: renewal}).Token()
	if err != nil {
		return "", "", oauthError(ctx, "Microsoft session refresh", err)
	}
	return token.AccessToken, token.RefreshToken, nil
}

func (c Client) Acquire(ctx context.Context, out io.Writer, deviceCode bool) (*oauth2.Token, error) {
	ctx = context.WithValue(ctx, oauth2.HTTPClient, c.http)
	if deviceCode {
		return c.device(ctx, out)
	}
	return c.callback(ctx, out)
}

func (c Client) device(ctx context.Context, out io.Writer) (*oauth2.Token, error) {
	device, err := c.oauth.DeviceAuth(ctx)
	if err != nil {
		return nil, oauthError(ctx, "Microsoft device-code request", err)
	}
	uri, err := url.Parse(device.VerificationURI)
	if err != nil || uri.Scheme != "https" || uri.User != nil ||
		(uri.Host != "microsoft.com" && uri.Host != "www.microsoft.com" && uri.Host != "login.microsoftonline.com") ||
		device.DeviceCode == "" || device.UserCode == "" || !device.Expiry.After(time.Now()) {
		return nil, errors.New("invalid device authorization response from Microsoft")
	}
	for _, char := range device.UserCode {
		if (char < 'A' || char > 'Z') && (char < '0' || char > '9') && char != '-' {
			return nil, errors.New("invalid device user code returned by Microsoft")
		}
	}
	if _, err := fmt.Fprintf(out, "Open %s and enter code %s. Press Ctrl+C to cancel.\n", uri, device.UserCode); err != nil {
		return nil, err
	}
	token, err := c.oauth.DeviceAccessToken(ctx, device)
	if err != nil {
		return nil, oauthError(ctx, "Microsoft device sign-in", err)
	}
	return token, nil
}

type callbackResult struct {
	code string
	err  error
}

func (c Client) callback(ctx context.Context, out io.Writer) (*oauth2.Token, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, failSignIn("could not start the local browser callback", "Run block-cli auth add microsoft --device-code")
	}
	defer func() { _ = listener.Close() }()
	address, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return nil, errors.New("could not determine the browser callback port")
	}
	port := address.Port
	c.oauth.RedirectURL = fmt.Sprintf("http://localhost:%d%s", port, callbackPath)
	verifier := oauth2.GenerateVerifier()
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, errors.New("could not prepare Microsoft sign-in")
	}
	state := base64.RawURLEncoding.EncodeToString(nonce[:])
	results := make(chan callbackResult, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Host != fmt.Sprintf("localhost:%d", port) ||
			subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			http.Error(w, "Invalid sign-in callback.", http.StatusBadRequest)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		result := callbackResult{code: q.Get("code")}
		if q.Get("error") != "" || result.code == "" {
			result.err = errors.New("sign-in was not authorized by Microsoft")
		}
		select {
		case results <- result:
			_, _ = fmt.Fprintln(w, "You can close this tab and return to Block.")
		default:
			http.Error(w, "Sign-in callback already received.", http.StatusGone)
		}
	})
	server := &http.Server{Handler: mux, ErrorLog: log.New(io.Discard, "", 0), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxHeaderBytes: 16 << 10}
	defer func() { _ = server.Close() }()
	serverStopped := make(chan struct{})
	go func() {
		_ = server.Serve(listener)
		close(serverStopped)
	}()
	authURL := c.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account"))
	if _, err := fmt.Fprintf(out, "Complete Microsoft sign-in in the browser. Press Ctrl+C to cancel.\n  %s\n", authURL); err != nil {
		return nil, err
	}
	if err := c.openBrowser(authURL); err != nil {
		if _, err := fmt.Fprintln(out, "Could not open the browser automatically. Open the link above manually."); err != nil {
			return nil, err
		}
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-serverStopped:
		return nil, errors.New("the browser callback stopped before completing sign-in")
	case result := <-results:
		if result.err != nil {
			return nil, result.err
		}
		token, err := c.oauth.Exchange(ctx, result.code, oauth2.VerifierOption(verifier))
		if err != nil {
			return nil, oauthError(ctx, "Microsoft code exchange", err)
		}
		return token, nil
	}
}

func oauthError(ctx context.Context, operation string, err error) error {
	if ctx.Err() != nil {
		return requestFailure(ctx, operation, err)
	}
	var oauthErr *oauth2.RetrieveError
	if errors.As(err, &oauthErr) {
		switch oauthErr.ErrorCode {
		case "invalid_client", "unauthorized_client":
			return failSignIn(operation+": Microsoft rejected this app registration", "Check the Microsoft app registration used by this build")
		case "access_denied", "authorization_declined":
			return failSignIn("sign-in with Microsoft was declined", "Start sign-in again and approve the request in the browser")
		case "expired_token", "invalid_grant":
			return failSignIn(operation+": authorization expired or is invalid", "Start sign-in again to get a new authorization link or device code")
		}
		if oauthErr.Response != nil {
			return serviceFailure(operation, oauthErr.Response.StatusCode)
		}
	}
	var networkErr net.Error
	if errors.As(err, &networkErr) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return requestFailure(ctx, operation, err)
	}
	return fmt.Errorf("%s: sign-in request failed", operation)
}
