package buildconfig

import (
	"errors"
	"regexp"
)

var (
	MicrosoftClientID string
	CurseForgeAPIKey  string

	clientIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	apiKeyPattern   = regexp.MustCompile(`^[a-zA-Z0-9$./_+=-]+$`)
)

func ValidMicrosoftClientID(value string) bool {
	return clientIDPattern.MatchString(value)
}

func ValidateInputs(clientID, apiKey string) error {
	if clientID != "" && !ValidMicrosoftClientID(clientID) {
		return errors.New("MICROSOFT_CLIENT_ID must be a UUID")
	}
	if apiKey != "" && !apiKeyPattern.MatchString(apiKey) {
		return errors.New("CURSEFORGE_API_KEY contains invalid characters")
	}
	return nil
}
