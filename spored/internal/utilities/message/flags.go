package message

import (
	"log/slog"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HasFlag reports whether a single message or pipe stage contains a top-level
// flag. It identifies fields but does not validate the complete message.
func HasFlag(raw, flag string) bool {
	found := false
	scanFlag(raw, flag, func(_, _ int) bool {
		found = true
		return false
	})
	return found
}

// LastBareField returns the final field after the subject, if it is bare and
// the message has balanced delimiters. It accepts partial names for completion.
func LastBareField(raw string) (string, bool) {
	var field string
	var bare bool
	ok := scanFields(raw, func(start, end, _ int, isBare bool) bool {
		field, bare = raw[start:end], isBare
		return true
	})
	return field, ok && bare
}

// RemoveFlag removes all top-level occurrences of flag from a single message
// or pipe stage. If scanning encounters malformed syntax, it logs an error and
// returns raw unchanged. It does not validate the complete message.
func RemoveFlag(raw, flag string) string {
	var out strings.Builder
	last := 0
	found := false
	if !scanFlag(raw, flag, func(start, end int) bool {
		out.WriteString(raw[last:start])
		last = end
		found = true
		return true
	}) {
		slog.Error("malformed message while removing flag")
		return raw
	}
	if !found {
		return raw
	}
	out.WriteString(raw[last:])
	return out.String()
}

func scanFlag(raw, flag string, visit func(start, end int) bool) bool {
	if flag == "" || !strings.Contains(raw, flag) {
		return true
	}

	return scanFields(raw, func(start, end, _ int, bare bool) bool {
		field := raw[start:end]
		if bare && !strings.HasPrefix(field, "~") && field != "|" && field == flag {
			return visit(start, end)
		}
		return true
	})
}

func scanFields(raw string, visit func(start, end, valueStart int, bare bool) bool) bool {
	limit := len(raw)
	fieldIndex := 0
	publish := false
	for i := 0; i < limit; {
		r, size := utf8.DecodeRuneInString(raw[i:limit])
		if unicode.IsSpace(r) {
			i += size
			continue
		}

		start := i
		valueStart := -1
		var quote rune
		var delimiters []rune
		bare := true
		for i < limit {
			r, size = utf8.DecodeRuneInString(raw[i:limit])
			if quote != 0 {
				if quote == '"' && r == '\\' && i+size < limit {
					_, nextSize := utf8.DecodeRuneInString(raw[i+size : limit])
					i += size + nextSize
					continue
				}
				if r == quote {
					quote = 0
				}
				i += size
				continue
			}
			if len(delimiters) == 0 && unicode.IsSpace(r) {
				break
			}
			switch r {
			case '"', '\'':
				bare = false
				quote = r
			case '[':
				bare = false
				delimiters = append(delimiters, ']')
			case '{':
				bare = false
				delimiters = append(delimiters, '}')
			case ']', '}':
				if len(delimiters) == 0 || delimiters[len(delimiters)-1] != r {
					return false
				}
				delimiters = delimiters[:len(delimiters)-1]
			case '=':
				bare = false
				if len(delimiters) == 0 && valueStart < 0 {
					valueStart = i + size
				}
			}
			i += size
		}
		if quote != 0 || len(delimiters) != 0 {
			return false
		}

		field := raw[start:i]
		if fieldIndex == 0 {
			publish = field == "publish"
		} else if !(publish && fieldIndex == 1) && !visit(start, i, valueStart, bare) {
			return true
		}
		fieldIndex++
	}
	return true
}
