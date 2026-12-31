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
	"spored/internal/utilities/out"
	"spored/internal/witness"
	"strings"
	"sync"
)

type guards struct {
	*base.Base
	mu     sync.RWMutex
	routes map[string][]string
}

func newGuards() *guards {
	return &guards{
		Base:   base.New().Set("mycelium", "guards"),
		routes: make(map[string][]string),
	}
}

func (g *guards) OnManifestAnnouncement(ctx manifest_event.IManifestAnnouncementContext) {
	entry := ctx.Manifest()
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, target := range entry.Guards {
		if !slices.Contains(g.routes[target], entry.ID) {
			g.routes[target] = append(g.routes[target], entry.ID)
			slices.Sort(g.routes[target])
		}
	}
}

func (g *guards) OnManifestWithdrawal(ctx manifest_event.IManifestWithdrawalContext) {
	entry := ctx.Manifest()
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, target := range entry.Guards {
		remaining := slices.DeleteFunc(g.routes[target], func(id string) bool { return id == entry.ID })
		if len(remaining) == 0 {
			delete(g.routes, target)
		} else {
			g.routes[target] = remaining
		}
	}
}

func (g *guards) providers(target string) []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return slices.Clone(g.routes[target])
}

func (m *Mycelium) approveGuardedRequest(request message_event.IRequestContext, providers []string) bool {
	payload, ok := requestPayload(request)
	if !ok {
		witness.Error(error.Malformed, error.Policy, "cannot prepare guard check", out.Pair("handle", request.Handle()))
		return false
	}
	for _, provider := range providers {
		if !m.checkGuard(provider, request, payload) {
			return false
		}
	}
	return true
}

func isGuardFrame(raw string) bool {
	if !strings.HasPrefix(raw, "guard ") {
		return false
	}
	parsed, ok := cparser.Parse(raw)
	return ok && parsed.Type == cparser.TypeGuard
}

func (m *Mycelium) checkGuard(provider string, request message_event.IRequestContext, payload string) bool {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		witness.Error(error.RuntimeFailure, error.Policy, "cannot generate guard check handle")
		return false
	}
	handle := "guard-" + hex.EncodeToString(random[:])
	raw := "guard check " + request.Command() + payload + " " + out.Pair("cast", request.Cast()).String() + " ~" + handle
	frame, ok := cparser.ParseAndValidate(raw)
	if !ok || frame.Type != cparser.TypeGuard {
		witness.Error(error.Malformed, error.Policy, "invalid guard check", out.Pair("handle", handle))
		return false
	}
	const hub = "dev.sporeos.SPORE"
	if !m.handles.mapHandle(handle, hub, provider) {
		return false
	}

	link := []out.IOut{out.Pair("handle", request.Handle()), out.Pair("check", handle), out.Pair("guard", provider)}
	witness.Spore("guard check", link...)
	response := m.awaitDispatch(handle, nil, error.Policy, request.Command(), hub, true, func() {
		check := message_event.Guard(raw, provider)
		event.Dispatch().Guard.Notify(check)
		if !check.WasHandled() {
			witness.Error(error.ConnectionFailure, error.Policy, "guard not connected", link...)
			failure := message_event.ResponseError(error.ConnectionFailure, error.Policy, "guard not connected", handle, request.Command(), hub)
			event.Dispatch().Message.Notify(message_event.Raw(failure.Message(), hub))
		}
	})
	verdict, ok := cparser.ParseAndValidate(response.Message())
	if !ok || response.Origin() != provider || verdict.Type != cparser.TypeResponse ||
		verdict.Handle != handle || verdict.Command != request.Command() || !slices.Contains(verdict.Flags, "ok") ||
		(verdict.Args["allowed"] != "true" && verdict.Args["allowed"] != "false") {
		witness.Error(error.NotPermitted, error.Policy, "guard failed to return a verdict", link...)
		return false
	}
	if verdict.Args["allowed"] == "false" {
		witness.Error(error.NotPermitted, error.Policy, "guard denied", link...)
		return false
	}
	witness.Spore("guard allowed", link...)
	return true
}
