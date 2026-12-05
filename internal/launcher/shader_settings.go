package launcher

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/magiconair/properties"
)

func decodeShaderSettings(data []byte) *properties.Properties {
	// Java stores non-BMP filenames as consecutive escaped UTF-16 units.
	// Normalize valid pairs before the Go properties parser decodes single units.
	decoded := make([]byte, 0, len(data))
	for i := 0; i < len(data); {
		if data[i] == '\\' && i+1 < len(data) {
			if r, ok := shaderSurrogatePair(data[i:]); ok {
				decoded = utf8.AppendRune(decoded, r)
				i += 12
				continue
			}
			decoded = append(decoded, '\\')
			i++
		}
		decoded = utf8.AppendRune(decoded, rune(data[i]))
		i++
	}
	loader := properties.Loader{Encoding: properties.UTF8, DisableExpansion: true}
	result, err := loader.LoadBytes(decoded)
	if err != nil {
		return nil
	}
	return result
}

func shaderSurrogatePair(data []byte) (rune, bool) {
	if len(data) < 12 || data[1] != 'u' || data[6] != '\\' || data[7] != 'u' {
		return 0, false
	}
	first, err := strconv.ParseUint(string(data[2:6]), 16, 16)
	if err != nil || first < 0xd800 || first > 0xdbff {
		return 0, false
	}
	last, err := strconv.ParseUint(string(data[8:12]), 16, 16)
	if err != nil || last < 0xdc00 || last > 0xdfff {
		return 0, false
	}
	return utf16.DecodeRune(rune(first), rune(last)), true
}

type shaderOption struct{ key, value string }

func setShaderOptions(data []byte, options []shaderOption) []byte {
	var updated strings.Builder
	newline, delimiter := "\n", "\n"
	if strings.Contains(string(data), "\r\n") {
		newline = "\r\n"
	} else if !strings.Contains(string(data), "\n") && strings.Contains(string(data), "\r") {
		newline, delimiter = "\r", "\r"
	}
	var logical strings.Builder
	for part := range strings.SplitAfterSeq(string(data), delimiter) {
		if part == "" {
			continue
		}
		line := strings.TrimRight(part, "\r\n")
		first := strings.TrimLeft(line, " \t\f")
		if logical.Len() == 0 && (strings.HasPrefix(first, "#") || strings.HasPrefix(first, "!") || first == "") {
			updated.WriteString(part)
			continue
		}
		logical.WriteString(part)
		if (len(line)-len(strings.TrimRight(line, "\\")))%2 != 0 {
			continue
		}
		if !isReplacedShaderSetting(logical.String(), options) {
			updated.WriteString(logical.String())
		}
		logical.Reset()
	}
	if logical.Len() > 0 && !isReplacedShaderSetting(logical.String(), options) {
		// Close an unrelated continuation at EOF so it cannot consume a new key.
		updated.WriteString(logical.String())
		if !strings.HasSuffix(logical.String(), delimiter) {
			updated.WriteString(newline)
		}
		updated.WriteString(newline)
	}
	if updated.Len() > 0 && !strings.HasSuffix(updated.String(), delimiter) {
		updated.WriteString(newline)
	}
	for _, option := range options {
		updated.WriteString(option.key)
		updated.WriteByte('=')
		for i, unit := range utf16.Encode([]rune(option.value)) {
			switch {
			case unit == '\\' || (i == 0 && unit == ' '):
				updated.WriteByte('\\')
				updated.WriteByte(byte(unit))
			case unit >= ' ' && unit <= '~':
				updated.WriteByte(byte(unit))
			default:
				fmt.Fprintf(&updated, "\\u%04x", unit)
			}
		}
		updated.WriteString(newline)
	}
	return []byte(updated.String())
}

func isReplacedShaderSetting(line string, options []shaderOption) bool {
	props := decodeShaderSettings([]byte(line))
	if props != nil {
		for _, option := range options {
			if _, present := props.Get(option.key); present {
				return true
			}
		}
	}
	return false
}
