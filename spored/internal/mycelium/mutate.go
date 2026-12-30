package mycelium

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	"spored/internal/utilities/error"
	"spored/internal/utilities/message"
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"sync"
)

type mutators struct {
	*base.Base
	mu     sync.RWMutex
	routes map[string][]string
}

func newMutators() *mutators {
	return &mutators{
		Base:   base.New().Set("mycelium", "mutators"),
		routes: make(map[string][]string),
	}
}

func (m *mutators) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	entry := ctx.Manifest()
	for _, target := range entry.Mutates {
		m.mu.Lock()
		providers := m.routes[target]
		if slices.Contains(providers, entry.ID) {
			m.mu.Unlock()
			continue
		}
		conflict := len(providers) > 0
		m.routes[target] = append(providers, entry.ID)
		m.mu.Unlock()
		if conflict {
			witness.Error(error.Collision, error.Policy, "multiple mutators for capability",
				out.Pair("capability", target), out.Pair("mutator", entry.ID))
		}
	}
}

func (m *mutators) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	entry := ctx.Manifest()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, target := range entry.Mutates {
		remaining := slices.DeleteFunc(m.routes[target], func(id string) bool { return id == entry.ID })
		if len(remaining) == 0 {
			delete(m.routes, target)
		} else {
			m.routes[target] = remaining
		}
	}
}

func (m *mutators) provider(target string) (id string, conflict bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	switch providers := m.routes[target]; len(providers) {
	case 0:
		return "", false
	case 1:
		return providers[0], false
	default:
		return "", true
	}
}

func isMutateFrame(raw string) bool {
	if !strings.HasPrefix(raw, "mutate ") {
		return false
	}
	parsed, ok := cparser.Parse(raw)
	return ok && parsed.Type == cparser.TypeMutate
}

func (m *Mycelium) mutateRequest(request message_event.IRequestContext, provider string) message_event.IRequestContext {
	payload, ok := requestPayload(request)
	if !ok {
		witness.Error(error.Malformed, error.Policy, "cannot prepare mutation", out.Pair("handle", request.Handle()))
		return nil
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		witness.Error(error.RuntimeFailure, error.Policy, "cannot generate mutation handle")
		return nil
	}
	handle := "mutate-" + hex.EncodeToString(random[:])
	raw := "mutate apply " + request.Command() + payload + " " + out.Pair("cast", request.Cast()).String() + " ~" + handle
	frame, ok := cparser.ParseAndValidate(raw)
	if !ok || frame.Type != cparser.TypeMutate {
		witness.Error(error.Malformed, error.Policy, "invalid mutation", out.Pair("handle", handle))
		return nil
	}
	const hub = "dev.sporeos.SPORE"
	if !m.handles.mapHandle(handle, hub, provider) {
		return nil
	}
	link := []out.IOut{out.Pair("handle", request.Handle()), out.Pair("mutation", handle), out.Pair("mutator", provider)}
	witness.Spore("mutate apply", link...)
	response := m.awaitDispatch(handle, nil, error.Policy, request.Command(), hub, true, func() {
		mutation := message_event.Mutate(raw, provider)
		event.Dispatch().Mutate.Notify(mutation)
		if !mutation.WasHandled() {
			witness.Error(error.ConnectionFailure, error.Policy, "mutator not connected", link...)
			failure := message_event.ResponseError(error.ConnectionFailure, error.Policy, "mutator not connected", handle, request.Command(), hub)
			event.Dispatch().Message.Notify(message_event.Raw(failure.Message(), hub))
		}
	})
	parsed, ok := cparser.ParseAndValidate(response.Message())
	if !ok || response.Origin() != provider || parsed.Type != cparser.TypeResponse ||
		parsed.Handle != handle || parsed.Command != request.Command() || !slices.Equal(parsed.Flags, []string{"ok"}) {
		witness.Error(error.NotPermitted, error.Policy, "mutator failed to return a patch", link...)
		return nil
	}
	patch, ok := mutationPatch(response.Message(), parsed.Args)
	if !ok {
		witness.Error(error.Malformed, error.Policy, "invalid mutation patch", link...)
		return nil
	}
	patched, ok := message.PatchArgs(request.Message(), patch)
	if !ok {
		witness.Error(error.Malformed, error.Policy, "cannot apply mutation patch", link...)
		return nil
	}
	witness.Spore("mutation applied", link...)
	return message_event.Request(patched, request.Cast(), request.Command(), request.Node(), request.Handle())
}

func mutationPatch(raw string, args map[string]string) (map[string]string, bool) {
	if strings.ContainsAny(raw, "\x00\r\n") {
		return nil, false
	}
	patch := make(map[string]string, len(args))
	header, success := true, false
	for start, end := range topLevelTokens(raw) {
		field := raw[start:end]
		if header {
			header = false
			continue
		}
		if field == "ok" && !success {
			success = true
			continue
		}
		key, _, ok := strings.Cut(field, "=")
		if !ok || key == "" || strings.ContainsAny(key, "\"'[]{}~<>|") || strings.HasPrefix(key, "spore.") {
			return nil, false
		}
		switch key {
		case "cast", "capture", "permission.token", "request.permission", "code", "what", "ok", "error", "cancelled":
			return nil, false
		}
		if _, parsed := args[key]; !parsed || patch[key] != "" {
			return nil, false
		}
		patch[key] = field
	}
	return patch, success && len(patch) == len(args)
}
