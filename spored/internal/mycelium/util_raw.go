package mycelium

import (
	"regexp"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"unicode"
)

var requestCwdField = regexp.MustCompile(`^cwd=(?:"(?:[^"\\\r\n\x00]|\\[^\r\n\x00])*"|'[^'\r\n\x00]*'|[^"'\[\]{}\s\x00]+)$`)

func shapeRawRequest(raw string) (string, bool) {
	raw = strings.TrimLeftFunc(raw, unicode.IsSpace)
	addressEnd := strings.IndexFunc(raw, unicode.IsSpace)
	if addressEnd < 0 {
		witness.Error(error.Malformed, error.Mycelium, "missing raw request handle")
		return "", false
	}

	body, handle, cwdField, ok := splitRequestText(raw[addressEnd:], "raw")
	if !ok {
		return "", false
	}
	shaped := raw[:addressEnd] + " " + out.Pair("raw", body).String()
	if cwdField != "" {
		shaped += " " + cwdField
	}
	return shaped + " ~" + handle, true
}

func splitRequestText(payload, kind string) (body, handle, cwdField string, ok bool) {
	var text strings.Builder
	keep, previousEnd := 0, 0
	for start, end := range topLevelTokens(payload) {
		token := payload[start:end]
		switch {
		case strings.HasPrefix(token, "~") && len(token) > 1:
			if strings.ContainsAny(token, ":=\"'[]{}\x00") || strings.ContainsFunc(token, unicode.IsSpace) {
				witness.Error(error.Malformed, error.Mycelium, "bad "+kind+" request handle")
				return "", "", "", false
			}
			if handle == "" {
				handle = token[1:]
			}
		case strings.HasPrefix(token, "cwd="):
			if !requestCwdField.MatchString(token) {
				witness.Error(error.Malformed, error.Mycelium, "bad "+kind+" request cwd")
				return "", "", "", false
			}
			cwdField = token
		default:
			previousEnd = end
			continue
		}
		// Drop the separator before metadata, keeping spacing within the raw text.
		text.WriteString(payload[keep:previousEnd])
		keep, previousEnd = end, end
	}
	if handle == "" {
		witness.Error(error.Malformed, error.Mycelium, "missing "+kind+" request handle")
		return "", "", "", false
	}
	text.WriteString(payload[keep:])
	return strings.TrimSpace(text.String()), handle, cwdField, true
}
