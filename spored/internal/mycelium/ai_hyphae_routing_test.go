// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package mycelium

import (
	"fmt"
	"spored/internal/base"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"spored/internal/node/request_node"
	"strings"
	"testing"
)

type hyphaeRoutingEndpoint struct {
	*base.Base
	calls  chan message_event.IRequestContext
	onCall func(message_event.IRequestContext)
}

func (e *hyphaeRoutingEndpoint) Api() []string {
	return []string{
		"dev.sporeos.HYPHAE.manifest.read",
		"dev.sporeos.HYPHAE.binary.hash",
		"dev.sporeos.HYPHAE.file.hash",
		"dev.sporeos.HYPHAE.hspawn",
		"dev.sporeos.HYPHAE.hkill",
		"dev.sporeos.HYPHAE.other",
		"other.protected",
	}
}

func (e *hyphaeRoutingEndpoint) OnRequest(ctx message_event.IRequestContext) {
	e.calls <- ctx
	if e.onCall != nil {
		e.onCall(ctx)
	}
	raw := fmt.Sprintf("~%s:%s ok", ctx.Handle(), ctx.Command())
	event.Dispatch().Message.Notify(message_event.Raw(raw, ctx.Node()))
}

type lazyRoutingWriter struct {
	message string
}

func (w *lazyRoutingWriter) WriteMessage(message string) {
	w.message = message
}

func TestProtectedCallsAreLimitedToHubInternalRequests(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	t.Cleanup(m.Close)
	endpoint := &hyphaeRoutingEndpoint{Base: base.New(), calls: make(chan message_event.IRequestContext, 10)}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	commands := []manifest.Command{}
	for _, command := range []string{"manifest.read", "binary.hash", "file.hash", "hspawn", "hkill", "other"} {
		commands = append(commands, manifest.Command{Name: command, Risk: manifest.Protected})
	}
	for _, man := range []*manifest.Manifest{
		{ID: "dev.sporeos.SPORE", Trust: manifest.System},
		{ID: "caller", Trust: manifest.System},
		{ID: "dev.sporeos.HYPHAE", Api: commands},
		{ID: "other", Api: []manifest.Command{{Name: "protected", Risk: manifest.Protected}}},
	} {
		m.commands.OnManifestAnnouncement(manifest_event.New(man))
		m.allowance.OnManifestAnnouncement(manifest_event.New(man))
	}

	for _, command := range endpoint.Api() {
		req := sync_event.Request(command+" ~hub", "dev.sporeos.SPORE")
		m.OnSynchronizedRequest(req)
		if req.Response() == nil || !strings.Contains(req.Response().Message(), " ok") {
			t.Fatalf("hub request %s: %v", command, req.Response())
		}
		<-endpoint.calls
	}

	for _, origin := range []string{"caller", "SPORE.pipe:caller", "dev.sporeos.SPORE:caller"} {
		for _, command := range []string{"dev.sporeos.HYPHAE.hspawn", "other.protected"} {
			req := sync_event.Request(command+" ~denied", origin)
			m.OnSynchronizedRequest(req)
			if req.Response() == nil || !strings.Contains(req.Response().Message(), "NotPermitted.Mycelium") {
				t.Fatalf("request %s from %s was not denied: %v", command, origin, req.Response())
			}
		}
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("unauthorized request reached Hyphae: %s", call.Message())
	default:
	}
}

func TestLazyHyphaeSpawnRoutesThroughMycelium(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(ctx message_event.IRequestContext) string { return "" })
	spore := &manifest.Manifest{ID: "dev.sporeos.SPORE", Trust: manifest.System}
	hyphae := &manifest.Manifest{
		ID: "dev.sporeos.HYPHAE", Api: []manifest.Command{{Name: "hspawn", Risk: manifest.Protected}},
	}
	dialog := &manifest.Manifest{
		ID: "dialog", Launch: manifest.Lazy, Namespace: manifest.Hyphae,
		Path: "/tmp/dialog/manifest.yaml", App: "dialog", Api: []manifest.Command{{Name: "open"}},
	}
	for _, man := range []*manifest.Manifest{spore, hyphae, dialog} {
		m.commands.OnManifestAnnouncement(manifest_event.New(man))
		m.allowance.OnManifestAnnouncement(manifest_event.New(man))
	}

	handler := request_node.New()
	handler.Open(dialog)
	t.Cleanup(handler.Close)
	writer := &lazyRoutingWriter{}
	hyphaeEndpoint := &hyphaeRoutingEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 1),
		onCall: func(message_event.IRequestContext) {
			handler.Connect(writer)
			handler.OnNodeReady(dialog.ID)
		},
	}
	event.Subscribe(hyphaeEndpoint)
	t.Cleanup(func() { event.Unsubscribe(hyphaeEndpoint) })

	m.OnMessage(message_event.Raw("dialog.open ~h", "caller"))
	if writer.message != "dialog.open ~h cast=caller" {
		t.Fatalf("forwarded request = %q", writer.message)
	}
	call := <-hyphaeEndpoint.calls
	if call.Command() != "dev.sporeos.HYPHAE.hspawn" || call.Origin() != "dev.sporeos.SPORE" {
		t.Fatalf("spawn request = %q from %q", call.Message(), call.Origin())
	}
	event.Dispatch().Message.Notify(message_event.Raw("~h:dialog.open ok", "dialog"))
	if response := pipeResult(t, endpoint); response.Origin() != "dialog" || !strings.Contains(response.Message(), " ok") {
		t.Fatalf("response = %q from %q", response.Message(), response.Origin())
	}
}

func TestUnexpectedNodeAndHubSuccessCannotImpersonateNodeResponse(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(ctx message_event.IRequestContext) string { return "" })
	m.OnMessage(message_event.Raw("source.read ~h", "caller"))
	pipeCall(t, endpoint)

	for _, response := range []message_event.IMessageContext{
		message_event.Raw("~h:source.read error code=Generic.Node what=failed", "other"),
		message_event.Raw("~h:source.read ok", "dev.sporeos.SPORE"),
	} {
		m.OnMessage(response)
		select {
		case received := <-endpoint.responses:
			t.Fatalf("unexpected response was delivered: %q", received.Message())
		default:
		}
	}

	m.OnMessage(message_event.Raw("~h:source.read ok", "source"))
	if response := pipeResult(t, endpoint); response.Origin() != "source" {
		t.Fatalf("response origin = %q", response.Origin())
	}
}

func TestHubErrorCannotConsumePipeReservation(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	if !m.handles.mapHandle("h", "caller", "") {
		t.Fatal("could not reserve pipe handle")
	}
	m.OnMessage(message_event.Raw("~h:source.read error code=Generic.Node what=failed", "dev.sporeos.SPORE"))
	select {
	case response := <-endpoint.responses:
		t.Fatalf("pipe reservation was consumed: %q", response.Message())
	default:
	}
	if destination, ok := m.handles.consumeHandle("h", ""); !ok || destination != "caller" {
		t.Fatalf("pipe reservation = %q, %t", destination, ok)
	}
}
