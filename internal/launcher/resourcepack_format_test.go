package launcher

import (
	"encoding/json"
	"testing"
)

func TestResourcePackCompatibilityRanges(t *testing.T) {
	for _, test := range []struct {
		fields string
		game   packFormat
		want   string
	}{
		{`"pack_format":34`, packFormat{major: 34}, "Compatible"},
		{`"pack_format":34`, packFormat{major: 35}, "Too old"},
		{`"pack_format":34`, packFormat{major: 33}, "Too new"},
		{`"pack_format":34,"supported_formats":34`, packFormat{major: 34}, "Compatible"},
		{`"pack_format":34,"supported_formats":[34,36]`, packFormat{major: 36}, "Compatible"},
		{`"pack_format":34,"supported_formats":{"min_inclusive":33,"max_inclusive":36}`, packFormat{major: 33}, "Compatible"},
		{`"pack_format":34,"supported_formats":[35,36]`, packFormat{major: 35}, "Unknown"},
		{`"pack_format":18,"supported_formats":[15,18]`, packFormat{major: 15}, "Too new"},
		{`"min_format":[97],"max_format":97`, packFormat{major: 97, minor: 100}, "Compatible"},
		{`"min_format":97,"max_format":[97,1]`, packFormat{major: 97, minor: 2}, "Too old"},
		{`"min_format":[97,2],"max_format":[97,3]`, packFormat{major: 97, minor: 1}, "Too new"},
		{`"min_format":[97,2],"max_format":[97,1]`, packFormat{major: 97, minor: 1}, "Unknown"},
		{`"min_format":97`, packFormat{major: 97}, "Unknown"},
		{`"pack_format":34`, packFormat{}, "Unknown"},
	} {
		var metadata resourcePackMetadata
		if err := json.Unmarshal([]byte(`{"pack":{`+test.fields+`}}`), &metadata); err != nil {
			t.Fatal(err)
		}
		if got := metadata.compatibility(test.game); got != test.want {
			t.Errorf("fields %s, game format %v: got %q, want %q", test.fields, test.game, got, test.want)
		}
	}
}
