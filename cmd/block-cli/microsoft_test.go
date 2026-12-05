package main

import (
	"testing"

	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/microsoft"
)

func TestMicrosoftSignInReport(t *testing.T) {
	failure := &microsoft.SignInFailure{
		Reason:   "Xbox family settings restrict sign-in for this account",
		NextStep: "Ask the family organizer to review the account's Xbox settings",
	}
	want := "Xbox family settings restrict sign-in for this account.\n" +
		"Ask the family organizer to review the account's Xbox settings."
	if got := reportSignInFailure(failure, "fallback text").Error(); got != want {
		t.Fatalf("unexpected sign-in report:\n%s", got)
	}
}

func TestMicrosoftSignInReportForMissingClientID(t *testing.T) {
	clientID := buildconfig.MicrosoftClientID
	buildconfig.MicrosoftClientID = ""
	t.Cleanup(func() { buildconfig.MicrosoftClientID = clientID })
	cmd := newRootCommand()
	cmd.SetArgs([]string{"auth", "add", "microsoft"})
	err := cmd.ExecuteContext(t.Context())
	want := "This build has no Microsoft Client ID.\n" +
		"Use a Block build configured with a Microsoft Client ID."
	if err == nil || err.Error() != want {
		t.Fatalf("unexpected sign-in result: %v", err)
	}
}
