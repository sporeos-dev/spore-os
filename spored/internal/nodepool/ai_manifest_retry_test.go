// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package nodes

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	registry_event "spored/internal/event/registry"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"spored/internal/mycelium"
	reg_el "spored/internal/registry/element"
	"spored/internal/utilities/file"
	"spored/internal/utilities/status"
	"strings"
	"testing"
	"time"
)

const manifestTestHyphaeID = "dev.sporeos.HYPHAE"

func TestDeferredManifestsAreLoadedWhenHyphaeConnects(t *testing.T) {
	const hubID = "dev.sporeos.SPORE"
	const aliasID = "dev.sporeos.foundry.alias"
	const badID = "dev.sporeos.foundry.invalid"
	const aliasYAML = "id: " + aliasID + "\ntrust: developer\nroles: [raw]\napi:\n  - name: run\n"

	event.Init()
	router := mycelium.New()
	router.Open()
	t.Cleanup(router.Close)
	pool := New()
	pool.Open()
	t.Cleanup(pool.Close)
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(&manifest.Manifest{ID: hubID, Trust: manifest.System}))

	dir := t.TempDir()
	hyphaePath := filepath.Join(dir, "hyphae.yaml")
	if err := os.WriteFile(hyphaePath, []byte("id: "+manifestTestHyphaeID+"\ntrust: developer\napi:\n  - name: manifest.read\n    risk: protected\n"), 0600); err != nil {
		t.Fatal(err)
	}
	aliasPath := filepath.Join(dir, "alias.yaml")
	badPath := filepath.Join(dir, "invalid.yaml")
	for _, path := range []string{aliasPath, badPath} {
		if err := os.WriteFile(path, nil, 0000); err != nil {
			t.Fatal(err)
		}
		if file.IsReadable(path) {
			t.Skip("cannot make an installed manifest unreadable for the current user")
		}
	}
	// Deliver the registry's startup announcements, with both user-space paths
	// inaccessible to the hub and Hyphae not yet connected.
	for _, entry := range []struct{ id, path string }{
		{manifestTestHyphaeID, hyphaePath}, {aliasID, aliasPath}, {badID, badPath},
	} {
		event.Dispatch().RegistryAnnouncement.Notify(registry_event.New(&reg_el.Element{
			ID: entry.id, Manifest: entry.path, Binary: hyphaePath, Checksum: "developer",
		}))
	}

	for _, wire := range []string{"alias ~before-raw status", "alias.run ~before-run"} {
		req := sync_event.Request(wire, hubID)
		event.Dispatch().SynchronizedRequest.Notify(req)
		if resp := req.Response(); resp == nil || !strings.Contains(resp.Message(), "unknown command") {
			t.Fatalf("request %q before Hyphae was ready: %v", wire, resp)
		}
	}

	hyphae, reader, handshake := connectManifestPeer(t, pool, manifestTestHyphaeID)
	checkManifestHandshake(t, reader)
	contents := map[string]string{aliasPath: aliasYAML, badPath: "id: ["}
	for range 2 {
		path := replyToManifestRead(t, hyphae, reader, contents)
		delete(contents, path)
	}
	waitForManifestHandshake(t, handshake)
	if got := pool.nodes[badID].Manifest().Status.Get(); got != status.Malformed {
		t.Fatalf("invalid manifest status = %s, want %s", got, status.Malformed)
	}
	// The handshake may reload a valid manifest, so check that startup itself
	// registered both commands before ever connecting Alias.
	for _, wire := range []string{"alias ~registered-raw status", "alias.run ~registered-run"} {
		req := sync_event.Request(wire, hubID)
		event.Dispatch().SynchronizedRequest.Notify(req)
		if resp := req.Response(); resp == nil || !strings.Contains(resp.Message(), "ConnectionFailure.Node") {
			t.Fatalf("request %q did not route to the installed, offline node: %v", wire, resp)
		}
	}
	hyphae.Close()
	waitForManifestCondition(t, "Hyphae disconnected", func() bool {
		return !pool.nodes[manifestTestHyphaeID].IsConnected()
	})

	hyphae, reader, handshake = connectManifestPeer(t, pool, manifestTestHyphaeID)
	checkManifestHandshake(t, reader)
	// Reconnect must finish without waiting for any more manifest read replies.
	waitForManifestHandshake(t, handshake)

	alias, aliasReader, aliasHandshake := connectManifestPeer(t, pool, aliasID)
	replyToManifestRead(t, hyphae, reader, map[string]string{aliasPath: aliasYAML})
	checkManifestHandshake(t, aliasReader)
	waitForManifestHandshake(t, aliasHandshake)
	for _, tc := range []struct{ wire, command, raw string }{
		{"alias ~raw status", aliasID, "status"},
		{"alias.run ~run", "alias.run", ""},
	} {
		req := sync_event.Request(tc.wire, hubID)
		done := make(chan struct{})
		go func() {
			event.Dispatch().SynchronizedRequest.Notify(req)
			close(done)
		}()
		line, err := aliasReader.ReadString('\n')
		if err != nil {
			t.Fatalf("Alias did not receive %q: %v", tc.wire, err)
		}
		parsed, ok := cparser.ParseAndValidate(line)
		if !ok || parsed.Command != tc.command || parsed.Args["raw"] != tc.raw {
			t.Fatalf("unexpected wire message for %q: %q", tc.wire, line)
		}
		writeManifestPeer(t, alias, fmt.Sprintf("~%s:%s ok", parsed.Handle, parsed.Command))
		select {
		case <-done:
			if resp := req.Response(); resp == nil || resp.Origin() != aliasID {
				t.Fatalf("missing Alias response for %q: %v", tc.wire, resp)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("request %q did not complete", tc.wire)
		}
	}
}

func connectManifestPeer(t *testing.T, pool *Pool, id string) (net.Conn, *bufio.Reader, <-chan struct{}) {
	t.Helper()
	hub, peer := net.Pipe()
	t.Cleanup(func() {
		peer.Close()
		hub.Close()
		waitForManifestCondition(t, id+" disconnected", func() bool { return !pool.nodes[id].IsConnected() })
	})
	if err := peer.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		pool.HandleConnection(hub)
		close(done)
	}()
	writeManifestPeer(t, peer, id)
	return peer, bufio.NewReader(peer), done
}

func checkManifestHandshake(t *testing.T, reader *bufio.Reader) {
	t.Helper()
	if line, err := reader.ReadString('\n'); err != nil || line != "OK\n" {
		t.Fatalf("handshake = %q, %v; want OK", line, err)
	}
}

func waitForManifestHandshake(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("handshake did not complete")
	}
}

func replyToManifestRead(t *testing.T, peer net.Conn, reader *bufio.Reader, contents map[string]string) string {
	t.Helper()
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("Hyphae did not receive manifest read: %v", err)
	}
	req, ok := cparser.ParseAndValidate(line)
	if !ok || req.Command != manifestTestHyphaeID+".manifest.read" {
		t.Fatalf("unexpected Hyphae request: %q", line)
	}
	path := req.Args["path"]
	content, ok := contents[path]
	if !ok {
		t.Fatalf("unexpected manifest path: %q", path)
	}
	writeManifestPeer(t, peer, fmt.Sprintf("~%s:%s ok content=%q", req.Handle, req.Command, content))
	return path
}

func writeManifestPeer(t *testing.T, peer net.Conn, line string) {
	t.Helper()
	if _, err := fmt.Fprintln(peer, line); err != nil {
		t.Fatalf("write %q: %v", line, err)
	}
}

func waitForManifestCondition(t *testing.T, description string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(time.Millisecond)
	}
}
