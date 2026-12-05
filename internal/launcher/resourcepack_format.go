package launcher

import (
	"cmp"
	"encoding/json"
	"math"
	"os"
)

type packFormat struct {
	major, minor int
}

func (f packFormat) compare(other packFormat) int {
	if f.major != other.major {
		return cmp.Compare(f.major, other.major)
	}
	return cmp.Compare(f.minor, other.minor)
}

func clientPackFormat(root *os.Root, client string) packFormat {
	var version struct {
		PackVersion json.RawMessage `json:"pack_version"`
	}
	if readArchiveJSON(root, client, "version.json", &version) {
		var formats struct {
			Resource int `json:"resource"`
			Major    int `json:"resource_major"`
			Minor    int `json:"resource_minor"`
		}
		if json.Unmarshal(version.PackVersion, &formats) == nil {
			if formats.Major > 0 && formats.Minor >= 0 {
				return packFormat{major: formats.Major, minor: formats.Minor}
			}
			if formats.Resource > 0 {
				return packFormat{major: formats.Resource}
			}
		}
		var legacy int
		if json.Unmarshal(version.PackVersion, &legacy) == nil && legacy > 0 {
			return packFormat{major: legacy}
		}
	}
	var metadata resourcePackMetadata
	if readArchiveJSON(root, client, "pack.mcmeta", &metadata) && metadata.Pack.Format > 0 {
		return packFormat{major: metadata.Pack.Format}
	}
	return packFormat{}
}

func (p resourcePackMetadata) compatibility(game packFormat) string {
	if game.major == 0 {
		return "Unknown"
	}
	first, last := p.formatRange(game)
	switch {
	case first.major <= 0 || last.major <= 0 || first.compare(last) > 0:
		return "Unknown"
	case game.compare(first) < 0:
		return "Too new"
	case game.compare(last) > 0:
		return "Too old"
	default:
		return "Compatible"
	}
}

func (p resourcePackMetadata) formatRange(game packFormat) (packFormat, packFormat) {
	const modernFormat = 65
	if len(p.Pack.Min) != 0 || len(p.Pack.Max) != 0 {
		if game.major >= modernFormat || p.Pack.Format <= 0 {
			return parsePackBound(p.Pack.Min, 0), parsePackBound(p.Pack.Max, math.MaxInt32)
		}
	}
	major := p.Pack.Format
	first, last := major, major
	// Clients before 23w31a only read pack_format. Later legacy clients read supported_formats too.
	if game.major >= 16 && len(p.Pack.Supported) > 0 {
		first, last = legacyPackRange(p.Pack.Supported)
	}
	if major <= 0 || major < first || major > last || game.major >= modernFormat && last >= modernFormat {
		return packFormat{}, packFormat{}
	}
	return packFormat{major: first}, packFormat{major: last, minor: math.MaxInt32}
}

func parsePackBound(raw json.RawMessage, defaultMinor int) packFormat {
	var major int
	if json.Unmarshal(raw, &major) == nil {
		return packFormat{major: major, minor: defaultMinor}
	}
	var pair []int
	if json.Unmarshal(raw, &pair) == nil {
		switch len(pair) {
		case 1:
			return packFormat{major: pair[0], minor: defaultMinor}
		case 2:
			if pair[1] >= 0 {
				return packFormat{major: pair[0], minor: pair[1]}
			}
		}
	}
	return packFormat{}
}

func legacyPackRange(raw json.RawMessage) (int, int) {
	var single int
	if json.Unmarshal(raw, &single) == nil {
		return single, single
	}
	var interval []int
	if json.Unmarshal(raw, &interval) == nil && len(interval) == 2 {
		return interval[0], interval[1]
	}
	var limits struct {
		Min int `json:"min_inclusive"`
		Max int `json:"max_inclusive"`
	}
	if json.Unmarshal(raw, &limits) == nil {
		return limits.Min, limits.Max
	}
	return 0, 0
}
