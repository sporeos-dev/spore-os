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
	"testing"
)

type ioRoutingEndpoint struct {
	*base.Base
	calls     chan message_event.IRequestContext
	responses chan message_event.IResponseContext
}

func (e *ioRoutingEndpoint) Api() []string {
	return []string{"caller.io.confirm", "dev.sporeos.shell.io.confirm"}
}

func (e *ioRoutingEndpoint) Ids() []string {
	return []string{"actor", "caller"}
}

func (e *ioRoutingEndpoint) OnRequest(ctx message_event.IRequestContext) {
	e.calls <- ctx
	raw := fmt.Sprintf("~%s:%s ok yes", ctx.Handle(), ctx.Command())
	event.Dispatch().Message.Notify(message_event.Raw(raw, ctx.Node()))
}

func (e *ioRoutingEndpoint) OnResponse(ctx message_event.IResponseContext) {
	e.responses <- ctx
}

func TestSynchronizedIOUsesOriginalRequester(t *testing.T) {
	for _, origin := range []string{"caller", "SPORE.pipe:caller"} {
		t.Run(origin, func(t *testing.T) {
			event.Init()
			m := New()
			m.Open()
			t.Cleanup(m.Close)

			endpoint := &ioRoutingEndpoint{Base: base.New(), calls: make(chan message_event.IRequestContext, 1)}
			event.Subscribe(endpoint)
			t.Cleanup(func() { event.Unsubscribe(endpoint) })

			for _, id := range []string{"caller", "dev.sporeos.shell"} {
				man := &manifest.Manifest{
					ID: id, Trust: manifest.System, Roles: []string{"io"},
					Api: []manifest.Command{{Name: "io.confirm"}},
				}
				event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
			}

			req := sync_event.Request(`io.confirm ~h body="Continue?"`, origin)
			m.OnSynchronizedRequest(req)
			if req.Response() == nil {
				t.Fatal("confirmation did not return a response")
			}

			select {
			case call := <-endpoint.calls:
				if call.Command() != "caller.io.confirm" || call.Message() != `caller.io.confirm ~h body="Continue?"` {
					t.Fatalf("routed command = %q, message = %q", call.Command(), call.Message())
				}
			default:
				t.Fatalf("request was not routed to the requester: %q", req.Response().Message())
			}
		})
	}
}

func TestAsynchronousIOUsesOriginalRequester(t *testing.T) {
	event.Init()
	m := New()
	m.Open()
	t.Cleanup(m.Close)

	endpoint := &ioRoutingEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 1),
		responses: make(chan message_event.IResponseContext, 1),
	}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	for _, id := range []string{"caller", "dev.sporeos.shell"} {
		man := &manifest.Manifest{
			ID: id, Trust: manifest.System, Roles: []string{"io"},
			Api: []manifest.Command{{Name: "io.confirm"}},
		}
		event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	}

	m.OnMessage(message_event.Raw(`io.confirm ~h body="Continue?"`, "actor:caller"))
	select {
	case call := <-endpoint.calls:
		if call.Command() != "caller.io.confirm" || call.Message() != `caller.io.confirm ~h body="Continue?"` || call.Cast() != "actor:caller" {
			t.Fatalf("routed command = %q, message = %q, cast = %q", call.Command(), call.Message(), call.Cast())
		}
	default:
		t.Fatal("request was not routed to the requester")
	}
	select {
	case response := <-endpoint.responses:
		if response.Destination() != "actor" {
			t.Fatalf("response destination = %q, want actor", response.Destination())
		}
	default:
		t.Fatal("response was not routed to the actor")
	}
}
