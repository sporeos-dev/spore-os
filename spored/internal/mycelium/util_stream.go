package mycelium

import (
	"spored/internal/utilities/error"
	"spored/internal/witness"
	"strings"
	"unicode"
	"unicode/utf8"
)

// extractStreamInfo returns the command for an opening frame, or the field
// name for a chunk or close frame.
func extractStreamInfo(raw string) (streamState, string, bool) {
	headerEnd := strings.IndexFunc(raw, unicode.IsSpace)
	if headerEnd < 0 {
		headerEnd = len(raw)
	}
	header := raw[:headerEnd]
	marker := strings.Index(header, "<<")
	state := streamChunk
	if close := strings.Index(header, ">>"); close >= 0 && (marker < 0 || close < marker) {
		marker = close
		state = streamClose
	}

	if marker >= 0 {
		name, ok := streamHeader(header[:marker])
		if !ok || strings.ContainsAny(raw, "\x00\r\n") ||
			(state == streamChunk && (marker+2 != len(header) || headerEnd == len(raw) || raw[headerEnd] != ' ')) ||
			(state == streamClose && (marker+2 != len(header) || headerEnd != len(raw))) {
			witness.Error(error.Malformed, error.Mycelium, "invalid stream frame")
			return state, "", false
		}
		return state, name, true
	}

	fields, valid := pipeFields(raw)
	if !valid {
		if hasStreamDeclaration(raw[headerEnd:]) {
			witness.Error(error.Malformed, error.Mycelium, "invalid stream opening")
			return streamOpen, "", false
		}
		return streamNone, "", true
	}
	if len(fields) == 0 {
		return streamNone, "", true
	}
	streamed := make(map[string]bool)
	arguments := make(map[string]int)
	open := false
	invalid := false
	for _, field := range fields[1:] {
		name, value, argument := strings.Cut(field, "=")
		if !argument {
			if field == "ok" || field == "error" {
				invalid = true
			}
			continue
		}
		arguments[name]++
		if strings.HasPrefix(value, "<<") {
			open = true
			if value != "<<" || !validStreamToken(name) || streamed[name] {
				invalid = true
			}
			streamed[name] = true
		}
	}
	if !open {
		return streamNone, "", true
	}
	for name := range streamed {
		if arguments[name] != 1 {
			invalid = true
		}
	}
	name, ok := streamHeader(fields[0])
	if !ok || invalid || strings.ContainsAny(raw, "\x00\r\n") {
		witness.Error(error.Malformed, error.Mycelium, "invalid stream opening")
		return streamOpen, "", false
	}
	return streamOpen, name, true
}

// hasStreamDeclaration finds a top-level declaration in a malformed opening.
func hasStreamDeclaration(raw string) bool {
	var quote rune
	var delimiters []rune
	hasEquals := false
	for i := 0; i < len(raw); {
		r, size := utf8.DecodeRuneInString(raw[i:])
		if quote != 0 {
			if quote == '"' && r == '\\' && i+size < len(raw) {
				_, next := utf8.DecodeRuneInString(raw[i+size:])
				i += size + next
				continue
			}
			if r == quote {
				quote = 0
			}
			i += size
			continue
		}
		if len(delimiters) == 0 && unicode.IsSpace(r) {
			hasEquals = false
			i += size
			continue
		}
		switch r {
		case '"', '\'':
			quote = r
		case '[':
			delimiters = append(delimiters, ']')
		case '{':
			delimiters = append(delimiters, '}')
		case ']', '}':
			if len(delimiters) > 0 && delimiters[len(delimiters)-1] == r {
				delimiters = delimiters[:len(delimiters)-1]
			}
		case '=':
			if len(delimiters) == 0 && !hasEquals {
				if strings.HasPrefix(raw[i+size:], "<<") {
					return true
				}
				hasEquals = true
			}
		}
		i += size
	}
	return false
}

// extractStreamFields returns the declared field names from an opening frame.
func extractStreamFields(raw string) ([]string, bool) {
	fields, ok := pipeFields(raw)
	if !ok {
		witness.Error(error.Malformed, error.Mycelium, "invalid stream opening fields")
		return nil, false
	}
	if len(fields) == 0 {
		return nil, true
	}

	var streamed []string
	for _, field := range fields[1:] {
		name, value, argument := strings.Cut(field, "=")
		if argument && value == "<<" {
			streamed = append(streamed, name)
		}
	}
	return streamed, true
}

func streamHeader(header string) (string, bool) {
	if !strings.HasPrefix(header, "~") {
		return "", false
	}
	handle, name, ok := strings.Cut(header[1:], ":")
	if !ok || !validStreamToken(handle) || !validStreamToken(name) {
		return "", false
	}
	return name, true
}

func validStreamToken(token string) bool {
	return token != "" && !strings.ContainsAny(token, "\x00:<>=\"'[]{}") &&
		strings.IndexFunc(token, unicode.IsSpace) < 0
}
