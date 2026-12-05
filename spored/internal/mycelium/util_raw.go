package mycelium

import (
	"regexp"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"unicode"
)

var rawCwdField = regexp.MustCompile(`^cwd=(?:"(?:[^"\\\r\n\x00]|\\[^\r\n\x00])*"|'[^'\r\n\x00]*'|[^"'\[\]{}\s\x00]+)$`)

func shapeRawRequest(raw string) (string, bool) {
	raw = strings.TrimLeftFunc(raw, unicode.IsSpace)
	addressEnd := strings.IndexFunc(raw, unicode.IsSpace)
	if addressEnd < 0 {
		witness.Error(error.Malformed, error.Mycelium, "missing raw request handle")
		return "", false
	}

	payload := raw[addressEnd:]
	var handle, cwd string
	var body strings.Builder
	keep, previousEnd := 0, 0
	for start, end := range topLevelTokens(payload) {
		token := payload[start:end]
		switch {
		case strings.HasPrefix(token, "~") && len(token) > 1:
			if strings.ContainsAny(token, ":=\"'[]{}\x00") || strings.ContainsFunc(token, unicode.IsSpace) {
				witness.Error(error.Malformed, error.Mycelium, "bad raw request handle")
				return "", false
			}
			if handle == "" {
				handle = token
			}
		case strings.HasPrefix(token, "cwd="):
			if !rawCwdField.MatchString(token) {
				witness.Error(error.Malformed, error.Mycelium, "bad raw request cwd")
				return "", false
			}
			cwd = " " + token
		default:
			previousEnd = end
			continue
		}
		// Drop the separator before metadata, keeping spacing within the raw text.
		body.WriteString(payload[keep:previousEnd])
		keep, previousEnd = end, end
	}
	if handle == "" {
		witness.Error(error.Malformed, error.Mycelium, "missing raw request handle")
		return "", false
	}
	body.WriteString(payload[keep:])
	return raw[:addressEnd] + " " + out.Pair("raw", strings.TrimSpace(body.String())).String() + cwd + " " + handle, true
}
