package launcher

import "testing"

func TestModVersionRequirements(t *testing.T) {
	current := modVersion{1, 20, 1}
	for _, test := range []struct {
		check      func(modVersion, string) versionMatch
		constraint string
		want       versionMatch
	}{
		{fabricVersionMatch, "*", versionMatches},
		{fabricVersionMatch, ">=1.20 <1.21", versionMatches},
		{fabricVersionMatch, "~1.20.2", versionMismatch},
		{fabricVersionMatch, "^1.20", versionMatches},
		{fabricVersionMatch, "1.20.x", versionMatches},
		{fabricVersionMatch, "1.20.*", versionMatches},
		{fabricVersionMatch, "1.21.x || 1.20.1", versionMatches},
		{fabricVersionMatch, "1.21.x || >=1.20.2-pre1", versionUnknown},
		{mavenVersionMatch, "[1.20.1,1.21)", versionMatches},
		{mavenVersionMatch, "[1.20.1]", versionMatches},
		{mavenVersionMatch, "(1.20.1,1.21)", versionMismatch},
		{mavenVersionMatch, "(,1.19],[1.20,1.21)", versionMatches},
		{mavenVersionMatch, "(,1.19],[1.21,)", versionMismatch},
		{mavenVersionMatch, "[1.20.1-rc1,1.21)", versionUnknown},
		{mavenVersionMatch, "1.21", versionUnknown},
	} {
		if got := test.check(current, test.constraint); got != test.want {
			t.Errorf("constraint %q: got %v, want %v", test.constraint, got, test.want)
		}
	}
}
