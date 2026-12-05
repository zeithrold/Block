package microsoft

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
)

// SignInFailure pairs a user-facing explanation with an actionable follow-up.
type SignInFailure struct {
	Reason   string
	NextStep string
}

func (e *SignInFailure) Error() string { return e.Reason }

func failSignIn(reason, nextStep string) error {
	return &SignInFailure{Reason: reason, NextStep: nextStep}
}

func requestFailure(ctx context.Context, stage string, err error) error {
	if errors.Is(ctx.Err(), context.Canceled) || errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	var networkErr net.Error
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) ||
		errors.As(err, &networkErr) && networkErr.Timeout() {
		return failSignIn(stage+" timed out", "Check your connection and try again")
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return failSignIn(stage+": could not resolve the service hostname", "Check your network or DNS settings and try again")
	}
	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return failSignIn(stage+": could not verify the service's TLS certificate", "Check your system clock and network settings")
	}
	return failSignIn(stage+": connection failed", "Check your connection and try again")
}

func serviceFailure(stage string, status int) error {
	switch {
	case status == http.StatusTooManyRequests:
		return failSignIn(fmt.Sprintf("%s: too many requests (HTTP %d)", stage, status), "Wait a moment and try again")
	case status >= 500 && status < 600:
		return failSignIn(fmt.Sprintf("%s: service unavailable (HTTP %d)", stage, status), "Try again later")
	default:
		return failSignIn(fmt.Sprintf("%s: service returned HTTP %d", stage, status), "Report the service and HTTP status if the error persists")
	}
}

func xboxFailure(stage string, status int, body io.Reader) error {
	if status >= 400 && status < 500 && status != http.StatusTooManyRequests {
		const limit = 16 << 10
		data, err := io.ReadAll(io.LimitReader(body, limit+1))
		var response struct {
			Code uint32 `json:"XErr"`
		}
		if err == nil && len(data) <= limit && json.Unmarshal(data, &response) == nil && response.Code != 0 {
			return xboxCodeFailure(stage, status, response.Code)
		}
	}
	return serviceFailure(stage, status)
}

// These XErr values are documented in the Xbox delegated authorization guide.
// Report an unknown code without inferring the account's enforcement status.
func xboxCodeFailure(stage string, status int, code uint32) error {
	var reason, hint string
	switch code {
	case 0x8015DC03:
		reason, hint = "this Xbox account is suspended", "Check the account's enforcement status on Xbox"
	case 0x8015DC05:
		reason, hint = "Xbox family settings restrict sign-in for this account", "Ask the family organizer to review the account's Xbox settings"
	case 0x8015DC0E:
		reason, hint = "this child account must join an Xbox family group", "Ask the family organizer to add the account and try again"
	case 0x8015DC10:
		reason, hint = "the Xbox account needs attention", "Sign in on xbox.com and follow the account prompts"
	case 0x8015DC13:
		reason, hint = "the Xbox account needs a gamertag change", "Sign in on xbox.com and follow the account prompts"
	case 0x8015DC31, 0x8015DC32:
		reason, hint = "Xbox sign-in is temporarily unavailable", "Try again later"
	default:
		return failSignIn(fmt.Sprintf("%s was denied (HTTP %d, XErr 0x%08X)", stage, status, code), "Sign in on xbox.com to check your account")
	}
	return failSignIn(reason, hint)
}
