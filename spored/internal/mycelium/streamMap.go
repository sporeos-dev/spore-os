package mycelium

import (
	"fmt"
	"spored/internal/base"
	"spored/internal/utilities/error"
	"spored/internal/utilities/message"
	"spored/internal/witness"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

type streamState int
const (
	streamNone streamState = iota
	streamOpen
	streamChunk
	streamClose
)

type fieldEntry struct {
	body     string
	complete bool
}

func newFieldEntry() *fieldEntry {
	return &fieldEntry{
		complete: false,
		body:     "",
	}
}

type streamEntry struct {
	handle     string
	capability string
	raw        string
	dest       string
	fields     map[string]*fieldEntry
	badFrame   bool
}

func newStreamEntry(handle, cap, raw, destination string) *streamEntry {
	return &streamEntry{
		handle:     handle,
		capability: cap,
		raw:        raw,
		dest:       destination,
		fields:     make(map[string]*fieldEntry),
	}
}

type streamMap struct {
	*base.Base
	mu sync.RWMutex

	streams map[string]*streamEntry
}

func newStreamMap() *streamMap {
	return &streamMap{
		Base:    base.New().Set("mycelium", "stream-map"),
		streams: make(map[string]*streamEntry),
	}
}
func (sm *streamMap) openHandle(handle, capability, raw, destination string) bool {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	if _, ok := sm.streams[handle]; ok {
		witness.Error(error.Collision, error.Mycelium, "handle already exists")
		return false
	}
	sm.streams[handle] = newStreamEntry(handle, capability, raw, destination)
	return true
}

func (sm *streamMap) openField(handle, field string) (string, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	entry, ok := sm.streams[handle]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "handle not found")
		return "", false
	}
	_, ok = entry.fields[field]
	if ok {
		witness.Error(error.Collision, error.Mycelium, "field exists")
		return "", false
	}
	entry.fields[field] = newFieldEntry()
	sm.streams[handle] = entry
	return entry.dest, true
}

func (sm *streamMap) appendChunk(handle, field, raw string) (string, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	entry, ok := sm.streams[handle]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "handle not found")
		return "", false
	}
	fe, ok := entry.fields[field]
	if !ok {
		entry.badFrame = true
		witness.Error(error.Missing, error.Mycelium, "field not found")
		return "", false
	}
	if fe.complete {
		entry.badFrame = true
		witness.Error(error.RuntimeFailure, error.Mycelium, "field already complete")
		return "", false
	}
	rawIn, ok := removeFirstField(raw)
	if !ok {
		entry.badFrame = true
		witness.Error(error.Malformed, error.Mycelium, "bad raw")
		return "", false
	}
	if strings.HasPrefix(rawIn, "//") {
		return entry.dest, true
	}
	fe.body += strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t").Replace(rawIn)
	return entry.dest, true
}

func (sm *streamMap) forceBadFrame(handle string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	entry, ok := sm.streams[handle]
	if !ok {
		return
	}
	entry.badFrame = true
}

func (sm *streamMap) closeField(handle, field string) (string, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	entry, ok := sm.streams[handle]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "handle not found")
		return "", false
	}
	fe, ok := entry.fields[field]
	if !ok {
		entry.badFrame = true
		witness.Error(error.Missing, error.Mycelium, "field not found")
		return "", false
	}
	if fe.complete {
		entry.badFrame = true
		witness.Error(error.RuntimeFailure, error.Mycelium, "field already complete")
		return "", false
	}
	fe.complete = true
	return entry.dest, true
}

// applicable, raw response, ok
func (sm *streamMap) completeHandle(handle, raw string) (bool, string, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	entry, ok := sm.streams[handle]
	if !ok {
		return false, "", true
	}
	delete(sm.streams, handle)
	potentialFailure := fmt.Sprintf(
		`~%s:%s error code=%s.%s what="invalid stream completion"`,
		handle,
		entry.capability,
		error.Malformed,
		error.Mycelium)

	if entry.badFrame {
		if !message.HasFlag(raw, "error") || message.HasFlag(raw, "ok") {
			witness.Error(error.Malformed, error.Mycelium, "invalid stream frame")
			potentialFailure = fmt.Sprintf(`~%s:%s error code=%s.%s what="invalid stream frame"`,
				handle, entry.capability, error.Malformed, error.Mycelium)
			return true, potentialFailure, false
		}
	} else if !message.HasFlag(raw, "error") {
		for _, fe := range entry.fields {
			if !fe.complete {
				witness.Error(error.RuntimeFailure, error.Mycelium, "field incomplete")
				return true, potentialFailure, false
			}
		}
	}

	fields := strings.Fields(raw)
	if len(fields) == 0 {
		witness.Error(error.Malformed, error.Mycelium, "bad raw")
		return true, potentialFailure, false
	}
	_, capability, ok := strings.Cut(fields[0], ":")
	if !ok || capability != entry.capability {
		witness.Error(error.Malformed, error.Mycelium, "capability mismatch")
		return true, potentialFailure, false
	}
	rawIn, ok := removeFirstField(raw)
	if !ok {
		witness.Error(error.Malformed, error.Mycelium, "bad raw")
		return true, potentialFailure, false
	}
	rawOut := entry.raw
	for field, fe := range entry.fields {
		if entry.badFrame || !fe.complete {
			rawOut, ok = message.RemoveArg(rawOut, field)
		} else {
			rawOut, ok = message.ReplaceArg(rawOut, field, fe.body)
		}
		if !ok {
			witness.Error(error.RuntimeFailure, error.Mycelium, "stream field assembly failed")
			return true, potentialFailure, false
		}
	}
	rawOut += " " + rawIn
	return true, rawOut, true
}

func removeFirstField(raw string) (string, bool) {
	i := strings.IndexFunc(raw, unicode.IsSpace)
	if i <= 0 {
		witness.Error(error.Malformed, error.Mycelium, "missing field separator")
		return "", false
	}
	_, size := utf8.DecodeRuneInString(raw[i:])
	return raw[i+size:], true
}
