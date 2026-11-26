// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package request_node

import (
	"fmt"
	"path/filepath"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"strings"
	"testing"
)

type readyMessageProbe struct {
	*base.Base
	messages []string
}

func (p *readyMessageProbe) OnMessage(ctx message_event.IMessageContext) {
	p.messages = append(p.messages, ctx.Message())
}

func TestLazyLaunchCompletesOnReadyAndRejectsConcurrentLaunch(t *testing.T) {
	event.Init()
	m := &manifest.Manifest{
		ID:        "com.example.node",
		Path:      filepath.Join(t.TempDir(), "node.manifest.spore.yaml"),
		App:       "example-binary",
		Namespace: manifest.Hyphae,
		Launch:    manifest.Lazy,
	}
	handler := New()
	handler.Open(m)
	t.Cleanup(handler.Close)
	writer := &lazyTestWriter{}

	probe := &readyMessageProbe{Base: base.New().SetName("ready-message-probe")}
	event.Subscribe(probe)
	t.Cleanup(func() { event.Unsubscribe(probe) })

	hyphae := &lazyTestHyphae{
		Base: base.New().SetName("ready-spawn-test"),
		handle: func(ctx sync_event.ISynchronizedRequestContext) {
			req, _ := cparser.ParseAndValidate(ctx.Message())

			// the spawn is in flight and nothing has connected yet
			handler.OnRequest(message_event.Request("node.command ~h2", "caller", "com.example.node.command", m.ID, "h2"))
			if writer.message != "" {
				t.Errorf("concurrent lazy request was forwarded: %q", writer.message)
			}

			// the node is connected but has not announced READY yet
			handler.Connect(writer)
			handler.OnNodeReady("com.example.other")
			if !handler.pending.Has("lazy") {
				t.Error("another node's READY must not complete the lazy launch")
			}

			handler.OnNodeReady(m.ID)
			if handler.pending.Has("lazy") {
				t.Error("its own READY should complete the lazy launch")
			}
			raw := fmt.Sprintf("~%s:%s ok", req.Handle, req.Command)
			ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
		},
	}
	event.Subscribe(hyphae)
	t.Cleanup(func() { event.Unsubscribe(hyphae) })

	handler.OnRequest(message_event.Request("node.command ~h1", "caller", "com.example.node.command", m.ID, "h1"))
	if writer.message != "node.command ~h1 cast=caller" {
		t.Fatalf("forwarded request = %q", writer.message)
	}

	found := false
	for _, msg := range probe.messages {
		if strings.HasPrefix(msg, "~h2:") && strings.Contains(msg, "error code=Collision") {
			found = true
		}
	}
	if !found {
		t.Fatalf("concurrent lazy request should be answered with Collision, messages: %q", probe.messages)
	}
}
