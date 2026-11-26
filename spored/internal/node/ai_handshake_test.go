// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package node

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	reg_el "spored/internal/registry/element"
	"spored/internal/utilities/file"
	"strings"
	"sync"
	"testing"
	"time"
)

type handshakeProbe struct {
	*base.Base
	requests       chan string
	release        chan struct{}
	reply          string
	connections    chan string
	failures       chan string
	disconnections chan string
}

func (p *handshakeProbe) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	p.requests <- ctx.Message()
	<-p.release
	req, ok := cparser.ParseAndValidate(ctx.Message())
	if !ok {
		return
	}
	raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, p.reply)
	ctx.Respond(message_event.Response(raw, "dev.sporeos.HYPHAE", req.Handle, ctx.Origin()))
}

func (p *handshakeProbe) OnNodeConnection(id string)        { p.connections <- id }
func (p *handshakeProbe) OnNodeConnectionFailure(id string) { p.failures <- id }
func (p *handshakeProbe) OnNodeDisconnection(id string)     { p.disconnections <- id }

func TestHandshakeWaitsForUserspaceBinaryVerification(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix file permissions to require user-space verification")
	}

	for _, tc := range []struct {
		name  string
		reply string
		want  string
	}{
		{"verified", `ok hash="sha256:expected"`, "OK\n"},
		{"mismatch", `ok hash="sha256:other"`, "FAIL manifest verification\n"},
		{"unavailable", `error code=Generic.Hyphae what="unavailable"`, "FAIL binary hash\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event.Init()
			const id = "com.example.node"
			dir := t.TempDir()
			binary := filepath.Join(dir, "binary")
			err := os.WriteFile(binary, []byte("binary"), 0000)
			if err != nil {
				t.Fatal(err)
			}
			if file.IsReadable(binary) {
				t.Skip("cannot make binary unreadable for the current user")
			}
			manifestPath := filepath.Join(dir, "node.manifest.spore.yaml")
			err = os.WriteFile(manifestPath, []byte("id: "+id+"\napp: binary\n"), 0600)
			if err != nil {
				t.Fatal(err)
			}
			checksum, err := file.CalculateChecksum(manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			single := New(&reg_el.Element{
				ID: id, Manifest: manifestPath, Checksum: checksum,
				Binary: binary, BinaryChecksum: "sha256:expected",
			})
			probe := &handshakeProbe{
				Base:     base.New().SetName("handshake-test"),
				requests: make(chan string, 1), release: make(chan struct{}), reply: tc.reply,
				connections: make(chan string, 1), failures: make(chan string, 1), disconnections: make(chan string, 1),
			}
			event.Subscribe(probe)
			socketDir, err := os.MkdirTemp("", "spore-handshake-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				err := os.Remove(socketDir)
				if err != nil {
					t.Errorf("remove socket directory: %v", err)
				}
			})
			listener, err := net.Listen("unix", filepath.Join(socketDir, "socket"))
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			client, err := net.Dial("unix", listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}

			var release sync.Once
			done := make(chan struct{})
			go func() {
				single.HandleConnection(conn, bufio.NewReader(conn), bufio.NewWriter(conn))
				close(done)
			}()
			t.Cleanup(func() {
				release.Do(func() { close(probe.release) })
				client.Close()
				conn.Close()
				select {
				case <-done:
				case <-time.After(time.Second):
					t.Error("handshake did not finish")
				}
				single.Close()
				event.Unsubscribe(probe)
			})

			select {
			case raw := <-probe.requests:
				req, ok := cparser.ParseAndValidate(raw)
				if !ok || req.Command != "dev.sporeos.HYPHAE.binary.hash" || req.Args["pid"] != fmt.Sprint(os.Getpid()) {
					t.Fatalf("unexpected verification request: %q", raw)
				}
			case <-time.After(time.Second):
				t.Fatal("binary verification did not start")
			}

			reader := bufio.NewReader(client)
			err = client.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
			if err != nil {
				t.Fatal(err)
			}
			line, err := reader.ReadString('\n')
			netErr, ok := err.(net.Error)
			if !ok || !netErr.Timeout() || line != "" {
				t.Fatalf("received handshake before verification: %q, %v", line, err)
			}
			if single.IsConnected() {
				t.Fatal("node connected before verification")
			}
			select {
			case id := <-probe.connections:
				t.Fatalf("premature connection announcement: %s", id)
			default:
			}

			err = client.SetReadDeadline(time.Now().Add(time.Second))
			if err != nil {
				t.Fatal(err)
			}
			release.Do(func() { close(probe.release) })
			line, err = reader.ReadString('\n')
			if err != nil || line != tc.want {
				t.Fatalf("handshake = %q, %v; want %q", line, err, tc.want)
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("handshake did not finish")
			}
			if tc.want == "OK\n" {
				select {
				case got := <-probe.connections:
					if got != id {
						t.Fatalf("connection ID = %q", got)
					}
				default:
					t.Fatal("missing connection announcement")
				}
				client.Close()
				select {
				case <-probe.disconnections:
				case <-time.After(time.Second):
					t.Fatal("node did not disconnect")
				}
			} else {
				select {
				case got := <-probe.failures:
					if got != id {
						t.Fatalf("failure ID = %q", got)
					}
				default:
					t.Fatal("missing failure announcement")
				}
				select {
				case got := <-probe.connections:
					t.Fatalf("unexpected connection announcement: %s", got)
				default:
				}
				if single.IsConnected() {
					t.Fatal("node connected after failed handshake")
				}
			}
		})
	}
}

func TestHyphaeDoesNotVerifyItself(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses Unix file permissions to require user-space verification")
	}
	event.Init()
	dir := t.TempDir()
	binary := filepath.Join(dir, "binary")
	err := os.WriteFile(binary, []byte("binary"), 0000)
	if err != nil {
		t.Fatal(err)
	}
	if file.IsReadable(binary) {
		t.Skip("cannot make binary unreadable for the current user")
	}
	const id = "dev.sporeos.HYPHAE"
	manifestPath := filepath.Join(dir, "hyphae.manifest.spore.yaml")
	err = os.WriteFile(manifestPath, []byte("id: "+id+"\napp: binary\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	checksum, err := file.CalculateChecksum(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	single := New(&reg_el.Element{ID: id, Manifest: manifestPath, Checksum: checksum, Binary: binary})
	defer single.Close()
	probe := &handshakeProbe{
		Base:     base.New().SetName("hyphae-handshake-test"),
		requests: make(chan string, 1), release: make(chan struct{}),
		connections: make(chan string, 1), failures: make(chan string, 1), disconnections: make(chan string, 1),
	}
	event.Subscribe(probe)
	defer event.Unsubscribe(probe)
	defer close(probe.release)

	server, client := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		single.HandleConnection(server, bufio.NewReader(server), bufio.NewWriter(server))
		close(done)
	}()
	err = client.SetReadDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(client).ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "FAIL ") {
		t.Fatalf("handshake = %q, %v; want FAIL", line, err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handshake did not finish")
	}
	select {
	case raw := <-probe.requests:
		t.Fatalf("Hyphae was asked to verify itself: %q", raw)
	default:
	}
	select {
	case got := <-probe.failures:
		if got != id {
			t.Fatalf("failure ID = %q", got)
		}
	default:
		t.Fatal("missing failure announcement")
	}
}
