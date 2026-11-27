// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package nodes

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"spored/internal/event"
	"spored/internal/manifest"
	"testing"
	"time"
)

func TestConnectionCannotUseHubIdentity(t *testing.T) {
	event.Init()
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	pool := New()
	pool.nodes["dev.sporeos.SPORE"] = lifecycleNode(t, "dev.sporeos.SPORE", manifest.Hyphae, binary)

	server, client := net.Pipe()
	defer client.Close()
	go pool.HandleConnection(server)
	if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintln(client, "dev.sporeos.SPORE"); err != nil {
		t.Fatal(err)
	}
	reply, err := bufio.NewReader(client).ReadString('\n')
	if err != nil || reply != "FAIL hub identity is reserved\n" {
		t.Fatalf("handshake = %q, %v", reply, err)
	}
}
