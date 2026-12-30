package message

import (
	"log/slog"
	"maps"
	"slices"
	"spored/internal/utilities/out"
	"spored/internal/utilities/parse"
	"strings"
)

// HasArg reports whether a single message or pipe stage contains a top-level
// argument. It identifies fields but does not validate the complete message.
func HasArg(raw, arg string) bool {
	if strings.TrimSpace(raw) == "" || arg == "" {
		slog.Error("cannot check argument in empty message or with empty name")
		return false
	}

	found := false
	if !scanFields(raw, func(start, _ int, valueStart int, _ bool) bool {
		if valueStart >= 0 && decodeArgText(raw[start:valueStart-1]) == arg {
			found = true
			return false
		}
		return true
	}) {
		slog.Error("malformed message while checking argument")
		return false
	}
	return found
}

// GetArg returns the decoded value of a top-level argument in a single message
// or pipe stage. It identifies fields but does not validate the complete message.
func GetArg(raw, arg string) (string, bool) {
	if strings.TrimSpace(raw) == "" || arg == "" {
		slog.Error("cannot get argument from empty message or with empty name")
		return "", false
	}

	var value string
	found := false
	if !scanFields(raw, func(start, end, valueStart int, _ bool) bool {
		if valueStart < 0 || decodeArgText(raw[start:valueStart-1]) != arg {
			return true
		}

		value = decodeArgText(raw[valueStart:end])
		found = true
		return true
	}) {
		slog.Error("malformed message while getting argument")
		return "", false
	}
	return value, found
}

// ReplaceArg replaces the last matching top-level argument with a quoted
// string value. It returns the original message and false if the argument is
// absent or the message is malformed; it does not validate the whole message.
func ReplaceArg(raw, arg, value string) (string, bool) {
	if strings.TrimSpace(raw) == "" || arg == "" {
		slog.Error("cannot replace argument in empty message or with empty name")
		return raw, false
	}

	start, end, valueStart := 0, 0, 0
	found := false
	if !scanFields(raw, func(fieldStart, fieldEnd, fieldValueStart int, _ bool) bool {
		if fieldValueStart >= 0 && decodeArgText(raw[fieldStart:fieldValueStart-1]) == arg {
			start, end, valueStart = fieldStart, fieldEnd, fieldValueStart
			found = true
		}
		return true
	}) {
		slog.Error("malformed message while replacing argument")
		return raw, false
	}
	if !found {
		return raw, false
	}

	key := raw[start : valueStart-1]
	return raw[:start] + out.Pair(key, value).String() + raw[end:], true
}

// PatchArgs merges validated key=value wire fields without changing other fields.
func PatchArgs(raw string, fields map[string]string) (string, bool) {
	if len(fields) == 0 {
		return raw, true
	}
	replaced := make(map[string]bool, len(fields))
	var result strings.Builder
	last := 0
	if !scanFields(raw, func(start, end, valueStart int, _ bool) bool {
		if valueStart >= 0 {
			key := decodeArgText(raw[start : valueStart-1])
			if field, ok := fields[key]; ok {
				result.WriteString(raw[last:start])
				result.WriteString(field)
				last = end
				replaced[key] = true
			}
		}
		return true
	}) {
		return "", false
	}
	result.WriteString(raw[last:])
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if !replaced[key] {
			result.WriteByte(' ')
			result.WriteString(fields[key])
		}
	}
	return result.String(), true
}

// RemoveArg removes the last matching top-level argument.
func RemoveArg(raw, arg string) (string, bool) {
	if strings.TrimSpace(raw) == "" || arg == "" {
		slog.Error("cannot remove argument from empty message or with empty name")
		return raw, false
	}

	start, end := 0, 0
	found := false
	if !scanFields(raw, func(fieldStart, fieldEnd, valueStart int, _ bool) bool {
		if valueStart >= 0 && decodeArgText(raw[fieldStart:valueStart-1]) == arg {
			start, end = fieldStart, fieldEnd
			found = true
		}
		return true
	}) {
		slog.Error("malformed message while removing argument")
		return raw, false
	}
	if !found {
		return raw, false
	}
	return raw[:start] + raw[end:], true
}

// GetArgIf returns the argument value, or fallback if the argument is absent.
func GetArgIf(raw, arg, fallback string) string {
	value, ok := GetArg(raw, arg)
	if !ok {
		return fallback
	}
	return value
}

// scanFields checks quote and container balance before decoding a field.
func decodeArgText(raw string) string {
	var out strings.Builder
	last := 0
	var delimiters []byte
	for i := 0; i < len(raw); {
		switch raw[i] {
		case '"', '\'':
			end := quoteEnd(raw, i)
			if len(delimiters) == 0 {
				out.WriteString(raw[last:i])
				out.WriteString(parse.UnquoteValue(raw[i:end]))
				last = end
			}
			i = end
		case '[', '{':
			delimiters = append(delimiters, raw[i])
			i++
		case ']', '}':
			delimiters = delimiters[:len(delimiters)-1]
			i++
		default:
			i++
		}
	}
	if last == 0 {
		return raw
	}
	out.WriteString(raw[last:])
	return out.String()
}

func quoteEnd(raw string, start int) int {
	quote := raw[start]
	for i := start + 1; i < len(raw); i++ {
		if quote == '"' && raw[i] == '\\' {
			i++
		} else if raw[i] == quote {
			return i + 1
		}
	}
	return len(raw)
}
