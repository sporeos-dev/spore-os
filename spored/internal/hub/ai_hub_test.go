// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package hub

import (
	"os"
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	"spored/internal/manifest"
	"spored/internal/mycelium"
	"spored/internal/node/role_node"
	"spored/internal/utilities/status"
	"strings"
	"testing"
)

func TestNewAndClose(t *testing.T) {}

type hintResponses struct {
	*base.Base
	messages []string
}

func (p *hintResponses) Ids() []string { return []string{"caller"} }

func (p *hintResponses) OnResponse(ctx message_event.IResponseContext) {
	p.messages = append(p.messages, ctx.Message())
	ctx.Handled()
}

func TestHubManifestProvidesHints(t *testing.T) {
	event.Init()
	m := mycelium.New()
	m.Open()
	defer m.Close()
	probe := &hintResponses{Base: base.New()}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)

	content, err := os.ReadFile("../../spored.manifest.spore.yaml")
	if err != nil {
		t.Fatal(err)
	}
	h := &Hub{hintHandler: role_node.Hint()}
	man := &manifest.Manifest{Status: status.New(), Notifier: h}
	if err := man.LoadContent(string(content)); err != nil {
		t.Fatal(err)
	}

	m.OnMessage(message_event.Raw("? SPORE.node.spawn ~h1", "caller"))
	if len(probe.messages) != 1 || !strings.Contains(probe.messages[0], `capability="dev.sporeos.SPORE.node.spawn"`) ||
		!strings.Contains(probe.messages[0], `required=["node="]`) {
		t.Fatalf("hub command hint = %v", probe.messages)
	}

	man.Close()
	m.OnMessage(message_event.Raw("? SPORE.node.spawn ~h2", "caller"))
	if len(probe.messages) != 2 || probe.messages[1] != "~h2:hint ok" {
		t.Fatalf("hint after hub manifest withdrawal = %v", probe.messages)
	}
}
