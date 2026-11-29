package mycelium

import (
	"spored/internal/base"
	"spored/internal/utilities/error"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"sync"
)

type handleEntry struct {
	origin    string
	responder string
}

type handleMap struct {
	*base.Base
	mu      sync.RWMutex
	handles map[string]handleEntry
}

func newHandleMap() *handleMap {
	return &handleMap{
		Base:    base.New().Set("mycelium", "handle-map"),
		handles: make(map[string]handleEntry),
	}
}

func (h *handleMap) mapHandle(handle, origin, responder string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	// if already exists
	if _, ok := h.handles[handle]; ok {
		witness.Error(error.Collision, error.Mycelium, "handle exists", out.Pair("handle", handle))
		return false
	}

	h.handles[handle] = handleEntry{origin, responder}
	return true
}

func (h *handleMap) checkHandle(handle, responder string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	entry, ok := h.handles[handle]
	return ok && (entry.responder == responder ||
		(responder == "dev.sporeos.SPORE" && entry.responder != ""))
}

func (h *handleMap) getRequester(handle string) (string, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	entry, ok := h.handles[handle]
	_, requester, _ := deconstructOrigin(entry.origin)
	return requester, ok
}

func (h *handleMap) consumeHandle(handle, responder string) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	entry, ok := h.handles[handle]
	if !ok {
		witness.Error(error.Missing, error.Mycelium, "handle missing", out.Pair("handle", handle))
		return "", false
	}
	if entry.responder != responder && (responder != "dev.sporeos.SPORE" || entry.responder == "") {
		witness.Error(error.NotPermitted, error.Mycelium, "response from unexpected node",
			out.Pair("handle", handle), out.Pair("origin", responder))
		return "", false
	}

	delete(h.handles, handle)
	_, _, actor := deconstructOrigin(entry.origin)
	return actor, true
}

func (h *handleMap) deleteHandle(handle string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.handles, handle)
}
