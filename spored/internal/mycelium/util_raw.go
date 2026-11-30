package mycelium

import (
	"spored/internal/utilities/out"
	"strings"
	"unicode"
)

func shapeRawRequest(raw string) (string, bool) {
	addressEnd := strings.IndexFunc(raw, unicode.IsSpace)
	if addressEnd < 0 {
		return "", false
	}
	trimmed := strings.TrimRightFunc(raw, unicode.IsSpace)
	handleStart := strings.LastIndexFunc(trimmed, unicode.IsSpace) + 1
	if handleStart <= addressEnd || handleStart >= len(trimmed) {
		return "", false
	}
	handle := trimmed[handleStart:]
	if len(handle) < 2 || handle[0] != '~' || strings.ContainsAny(handle, ":\x00") {
		return "", false
	}
	body := strings.TrimSpace(trimmed[addressEnd:handleStart])
	return raw[:addressEnd] + " " + out.Pair("raw", body).String() + " " + handle, true
}
