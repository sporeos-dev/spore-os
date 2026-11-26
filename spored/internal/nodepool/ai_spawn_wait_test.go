// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package nodes

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"testing"
	"time"
)

func TestNodeSpawnWaitsForHandshakeResult(t *testing.T) {
	for _, tc := range []struct {
		name   string
		signal func(string)
		want   bool
	}{
		{"connected", func(id string) { event.Dispatch().NodeConnection.Notify(id) }, true},
		{"denied", func(id string) { event.Dispatch().NodeConnectionFailure.Notify(id) }, false},
		{"timeout", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event.Init()
			const id = "com.example.clock"
			p := New()
			p.pending.WithTimeout(250 * time.Millisecond)
			p.Open()
			t.Cleanup(p.Close)
			p.nodes[id] = lifecycleNode(t, id, manifest.Hyphae, filepath.Join(t.TempDir(), "binary"))

			started := make(chan struct{}, 1)
			handler := &lifecycleHyphae{
				Base: base.New().SetName("spawn-wait-test"),
				handle: func(ctx sync_event.ISynchronizedRequestContext) {
					req, ok := cparser.ParseAndValidate(ctx.Message())
					if !ok {
						return
					}
					raw := fmt.Sprintf("~%s:%s ok", req.Handle, req.Command)
					ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
					started <- struct{}{}
				},
			}
			event.Subscribe(handler)
			t.Cleanup(func() { event.Unsubscribe(handler) })

			result := make(chan bool, 1)
			go func() { result <- p.nodeSpawn("clock") }()

			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("Hyphae spawn was not requested")
			}
			select {
			case got := <-result:
				t.Fatalf("spawn returned %t before the handshake", got)
			case <-time.After(25 * time.Millisecond):
			}

			if tc.signal != nil {
				tc.signal(id)
			}
			select {
			case got := <-result:
				if got != tc.want {
					t.Fatalf("nodeSpawn() = %t, want %t", got, tc.want)
				}
			case <-time.After(time.Second):
				t.Fatal("spawn did not finish")
			}
			if p.pending.Has(id) {
				t.Fatal("spawn left a pending waiter")
			}
			if tc.signal == nil {
				event.Dispatch().NodeConnection.Notify(id)
				if p.pending.Has(id) {
					t.Fatal("late connection restored a waiter")
				}
			}
		})
	}
}

func TestNodeSpawnCompletesAfterRealHandshake(t *testing.T) {
	event.Init()
	const id = "com.example.clock"
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	p := New()
	p.Open()
	t.Cleanup(p.Close)
	single := lifecycleNode(t, id, manifest.Hyphae, binary)
	p.nodes[id] = single

	started := make(chan struct{}, 1)
	handler := &lifecycleHyphae{
		Base: base.New().SetName("spawn-handshake-test"),
		handle: func(ctx sync_event.ISynchronizedRequestContext) {
			req, ok := cparser.ParseAndValidate(ctx.Message())
			if !ok {
				return
			}
			raw := fmt.Sprintf("~%s:%s ok", req.Handle, req.Command)
			ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
			started <- struct{}{}
		},
	}
	event.Subscribe(handler)
	t.Cleanup(func() { event.Unsubscribe(handler) })

	result := make(chan bool, 1)
	go func() { result <- p.nodeSpawn("clock") }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("Hyphae spawn was not requested")
	}

	server, client := net.Pipe()
	defer client.Close()
	handshakeDone := make(chan struct{})
	go func() {
		p.HandleConnection(server)
		close(handshakeDone)
	}()
	err = client.SetDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintln(client, id)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := bufio.NewReader(client).ReadString('\n')
	if err != nil || reply != "OK\n" {
		t.Fatalf("handshake = %q, %v; want OK", reply, err)
	}
	select {
	case got := <-result:
		if !got {
			t.Fatal("spawn failed after a successful handshake")
		}
	case <-time.After(time.Second):
		t.Fatal("spawn did not finish after the handshake")
	}
	select {
	case <-handshakeDone:
	case <-time.After(time.Second):
		t.Fatal("handshake handler did not finish")
	}
	client.Close()
	deadline := time.After(time.Second)
	for single.IsConnected() {
		select {
		case <-deadline:
			t.Fatal("node did not disconnect")
		default:
			time.Sleep(time.Millisecond)
		}
	}
}
