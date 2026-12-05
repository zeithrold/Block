package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/zeithrold/block/internal/buildconfig"
	"github.com/zeithrold/block/internal/engine"
)

func TestMicrosoftSignInReport(t *testing.T) {
	failure := &engine.MicrosoftSignInError{
		Reason:   "Xbox family settings restrict sign-in for this account",
		NextStep: "Ask the family organizer to review the account's Xbox settings",
	}
	want := "Xbox family settings restrict sign-in for this account.\n" +
		"Ask the family organizer to review the account's Xbox settings."
	if got := reportSignInFailure(failure, "fallback text").Error(); got != want {
		t.Fatalf("unexpected sign-in report:\n%s", got)
	}
}

func TestMicrosoftAuthorizationPresentation(t *testing.T) {
	const address = "https://www.microsoft.com/fixture"
	var output strings.Builder
	if err := presentAuthorization(&output, engine.MicrosoftAuthorization{URL: address}, func(url string) error {
		if url != address || !strings.Contains(output.String(), address) {
			t.Fatal("the link must be presented before trying to open the browser")
		}
		return errors.New("fixture browser failure")
	}); err != nil || !strings.Contains(output.String(), "Open the link above manually") {
		t.Fatalf("missing manual browser instructions %q, %v", output.String(), err)
	}
	output.Reset()
	if err := presentAuthorization(&output, engine.MicrosoftAuthorization{URL: address, UserCode: "TEST-CODE"}, func(string) error {
		t.Fatal("device authorization should present instructions for manual entry")
		return nil
	}); err != nil || !strings.Contains(output.String(), "enter code TEST-CODE") {
		t.Fatalf("missing device authorization instructions %q, %v", output.String(), err)
	}
}

func TestMicrosoftSignInReportForMissingClientID(t *testing.T) {
	clientID := buildconfig.MicrosoftClientID
	buildconfig.MicrosoftClientID = ""
	t.Cleanup(func() { buildconfig.MicrosoftClientID = clientID })
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"auth", "add", "microsoft"})
	err := cmd.ExecuteContext(t.Context())
	want := "This build has no Microsoft Client ID.\n" +
		"Use a Block build configured with a Microsoft Client ID."
	if err == nil || err.Error() != want {
		t.Fatalf("unexpected sign-in result: %v", err)
	}
}
