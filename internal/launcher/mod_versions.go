package launcher

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Range checks deliberately compare only numeric versions. Loaders normalize
// snapshots and qualifiers differently, so unsupported forms remain unverified.
type modVersion [4]uint32

func parseModVersion(value string) (modVersion, bool) {
	var version modVersion
	parts := strings.Split(value, ".")
	if len(parts) > len(version) {
		return version, false
	}
	for i, part := range parts {
		if part == "" || strings.ContainsFunc(part, func(r rune) bool { return r < '0' || r > '9' }) {
			return version, false
		}
		number, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return version, false
		}
		version[i] = uint32(number)
	}
	return version, true
}

type versionMatch uint8

const (
	versionUnknown versionMatch = iota
	versionMatches
	versionMismatch
)

func fabricVersionMatch(current modVersion, expression string) versionMatch {
	unknown := false
	for alternative := range strings.SplitSeq(expression, " || ") {
		result := fabricVersionGroup(current, strings.Fields(alternative))
		if result == versionMatches {
			return versionMatches
		}
		unknown = unknown || result == versionUnknown
	}
	if unknown {
		return versionUnknown
	}
	return versionMismatch
}

func fabricVersionGroup(current modVersion, predicates []string) versionMatch {
	if len(predicates) == 0 {
		return versionUnknown
	}
	result := versionMatches
	for _, predicate := range predicates {
		switch fabricVersionPredicate(current, predicate) {
		case versionUnknown:
			return versionUnknown
		case versionMismatch:
			result = versionMismatch
		}
	}
	return result
}

func fabricVersionPredicate(current modVersion, expression string) versionMatch {
	if expression == "*" {
		return versionMatches
	}
	value := strings.TrimLeft(expression, "><=~^")
	op := expression[:len(expression)-len(value)]
	value, _, _ = strings.Cut(value, "+")
	if base, wildcard := strings.CutSuffix(strings.ToLower(value), ".x"); wildcard || strings.HasSuffix(value, ".*") {
		base = strings.TrimSuffix(base, ".*")
		bound, ok := parseModVersion(base)
		components := strings.Count(base, ".") + 1
		if !ok || (op != "" && op != "=") || components >= len(bound) {
			return versionUnknown
		}
		return matchVersion(slices.Equal(current[:components], bound[:components]))
	}
	bound, ok := parseModVersion(value)
	if !ok {
		return versionUnknown
	}
	order := slices.Compare(current[:], bound[:])
	switch op {
	case "", "=":
		return matchVersion(order == 0)
	case ">=":
		return matchVersion(order >= 0)
	case ">":
		return matchVersion(order > 0)
	case "<=":
		return matchVersion(order <= 0)
	case "<":
		return matchVersion(order < 0)
	case "~":
		if !strings.Contains(value, ".") {
			return versionUnknown
		}
		return matchVersion(order >= 0 && current[0] == bound[0] && current[1] == bound[1])
	case "^":
		return matchVersion(order >= 0 && current[0] == bound[0])
	default:
		return versionUnknown
	}
}

var mavenInterval = regexp.MustCompile(`^[\[(]([^\[\]()]*?)[\])]`)

func mavenVersionMatch(current modVersion, expression string) versionMatch {
	remaining := strings.TrimSpace(expression)
	for remaining != "" {
		interval := mavenInterval.FindString(remaining)
		if interval == "" {
			return versionUnknown
		}
		result := mavenVersionInterval(current, interval)
		if result != versionMismatch {
			return result
		}
		remaining = strings.TrimSpace(remaining[len(interval):])
		if remaining == "" {
			return versionMismatch
		}
		next, ok := strings.CutPrefix(remaining, ",")
		if !ok {
			return versionUnknown
		}
		remaining = strings.TrimSpace(next)
	}
	return versionUnknown
}

func mavenVersionInterval(current modVersion, interval string) versionMatch {
	first, last, rangeFound := strings.Cut(interval[1:len(interval)-1], ",")
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	minVersion, minOK := parseModVersion(first)
	if !rangeFound {
		if !minOK || interval[0] != '[' || interval[len(interval)-1] != ']' {
			return versionUnknown
		}
		return matchVersion(current == minVersion)
	}
	maxVersion, maxOK := parseModVersion(last)
	if (first != "" && !minOK) || (last != "" && !maxOK) || (minOK && maxOK && slices.Compare(minVersion[:], maxVersion[:]) > 0) {
		return versionUnknown
	}
	lower := slices.Compare(current[:], minVersion[:])
	upper := slices.Compare(current[:], maxVersion[:])
	return matchVersion((first == "" || lower > 0 || (lower == 0 && interval[0] == '[')) &&
		(last == "" || upper < 0 || (upper == 0 && interval[len(interval)-1] == ']')))
}

func matchVersion(allowed bool) versionMatch {
	if allowed {
		return versionMatches
	}
	return versionMismatch
}

func displayModRange(constraint string) string {
	if minimum, ok := strings.CutPrefix(constraint, ">="); ok {
		if _, numeric := parseModVersion(minimum); numeric {
			return minimum + "+"
		}
	}
	if minimum, ok := strings.CutSuffix(strings.TrimPrefix(constraint, "["), ",)"); ok && strings.HasPrefix(constraint, "[") {
		if _, numeric := parseModVersion(minimum); numeric {
			return minimum + "+"
		}
	}
	return strings.ReplaceAll(constraint, " || ", " or ")
}
