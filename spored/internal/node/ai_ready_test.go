// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package node

import (
	"bufio"
	"net"
	"os"
	"path/filepath"
	"spored/internal/base"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	reg_el "spored/internal/registry/element"
	"strings"
	"testing"
	"time"
)

func TestReadMessageWithQuotedManifestContent(t *testing.T) {
	const manifest = `~h1:HYPHAE.manifest.read ok content="name: example\r\n# literal << and >>\n"`
	const next = "~h2:example.next ok"
	s := &Single{reader: bufio.NewReader(strings.NewReader(manifest + "\r\n" + next + "\n"))}
	for _, want := range []string{manifest, next} {
		got, status, err := s.readMessage()
		if status != readOK || err != nil || got != want {
			t.Fatalf("readMessage() = %q, %v, %v; want %q", got, status, err, want)
		}
	}
}

type readyProbe struct {
	*base.Base
	ready    chan string
	messages chan string
}

func (p *readyProbe) OnNodeReady(id string) { p.ready <- id }
func (p *readyProbe) OnMessage(ctx message_event.IMessageContext) {
	p.messages <- ctx.Message()
}

func TestReadyLineFiresNodeReadyOncePerConnection(t *testing.T) {
	event.Init()
	const id = "com.example.node"
	path := filepath.Join(t.TempDir(), "node.manifest.spore.yaml")
	if err := os.WriteFile(path, []byte("id: "+id+"\napp: node\n"), 0600); err != nil {
		t.Fatal(err)
	}
	single := New(&reg_el.Element{ID: id, Manifest: path, Binary: "node"})
	t.Cleanup(single.Close)

	probe := &readyProbe{
		Base:     base.New().SetName("ready-test"),
		ready:    make(chan string, 4),
		messages: make(chan string, 4),
	}
	event.Subscribe(probe)
	t.Cleanup(func() { event.Unsubscribe(probe) })

	conn, peer := net.Pipe()
	single.conn = conn
	single.reader = bufio.NewReader(conn)
	single.writer = newWriter(conn, bufio.NewWriter(conn), id)
	done := make(chan struct{})
	go func() {
		single.listen()
		close(done)
	}()

	if _, err := peer.Write([]byte("READY\n\nREADY\n")); err != nil {
		t.Fatal(err)
	}
	peer.Close()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("node did not disconnect")
	}

	if got := len(probe.ready); got != 1 {
		t.Fatalf("NodeReady fired %d times, want 1", got)
	}
	if got := <-probe.ready; got != id {
		t.Fatalf("NodeReady id = %q, want %q", got, id)
	}
	if got := len(probe.messages); got != 0 {
		t.Fatalf("READY should not be routed as a message, got %d", got)
	}
}
