// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package mycelium

import (
	"spored/internal/base"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	role_event "spored/internal/event/role"
	"spored/internal/manifest"
	"strings"
	"testing"
)

type delegatedRoutingProbe struct {
	*base.Base
	streams   chan string
	responses chan message_event.IResponseContext
}

func (p *delegatedRoutingProbe) Ids() []string { return []string{"actor"} }

func (p *delegatedRoutingProbe) OnStream(ctx role_event.IStreamContext) {
	p.streams <- ctx.Selected()
}

func (p *delegatedRoutingProbe) OnResponse(ctx message_event.IResponseContext) {
	p.responses <- ctx
}

func TestDelegatedStreamAndResponseDestinations(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	probe := &delegatedRoutingProbe{
		Base: base.New(), streams: make(chan string, 3),
		responses: make(chan message_event.IResponseContext, 1),
	}
	event.Subscribe(probe)
	t.Cleanup(func() { event.Unsubscribe(probe) })

	m.OnMessage(message_event.Raw("source.read ~h", "actor:caller"))
	call := pipeCall(t, endpoint)
	if call.Cast() != "actor:caller" || call.Origin() != "caller" {
		t.Fatalf("request cast = %q, origin = %q", call.Cast(), call.Origin())
	}
	for _, raw := range []string{
		"~h:source.read output=<<",
		"~h:output<< hello",
		"~h:output>>",
		"~h:source.read ok",
	} {
		m.OnMessage(message_event.Raw(raw, "source"))
	}

	for i := 0; i < 3; i++ {
		select {
		case selected := <-probe.streams:
			if selected != "caller" {
				t.Fatalf("stream destination = %q, want caller", selected)
			}
		default:
			t.Fatal("missing stream frame")
		}
	}
	select {
	case response := <-probe.responses:
		if response.Destination() != "actor" || !strings.Contains(response.Message(), "output=") {
			t.Fatalf("response = %q, destination = %q", response.Message(), response.Destination())
		}
	default:
		t.Fatal("final response was not routed to the actor")
	}
	select {
	case response := <-endpoint.responses:
		t.Fatalf("response unexpectedly routed to caller: %q", response.Message())
	default:
	}
}

func TestDelegatedRequestAuthorizesRequester(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(message_event.IRequestContext) string { return "" })
	m.allowance.OnManifestWithdrawal(manifest_event.New(&manifest.Manifest{ID: "caller", Trust: manifest.System}))
	m.allowance.OnManifestAnnouncement(manifest_event.New(&manifest.Manifest{ID: "actor", Trust: manifest.System}))

	probe := &delegatedRoutingProbe{
		Base: base.New(), streams: make(chan string, 1),
		responses: make(chan message_event.IResponseContext, 1),
	}
	event.Subscribe(probe)
	t.Cleanup(func() { event.Unsubscribe(probe) })

	m.OnMessage(message_event.Raw("source.read ~h", "actor:caller"))
	select {
	case response := <-probe.responses:
		if response.Destination() != "actor" || !strings.Contains(response.Message(), "NotPermitted.Mycelium") {
			t.Fatalf("response = %q, destination = %q", response.Message(), response.Destination())
		}
	default:
		t.Fatal("denial was not routed to the actor")
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("unauthorized request was forwarded: %q", call.Message())
	default:
	}
}
