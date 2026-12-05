package buildconfig

import "regexp"

var (
	MicrosoftClientID string
	CurseForgeAPIKey  string

	clientIDPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
)

func ValidMicrosoftClientID(value string) bool {
	return clientIDPattern.MatchString(value)
}
