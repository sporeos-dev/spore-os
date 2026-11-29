// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package permission

import (
	"fmt"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/utilities/out"
	"strings"
	"testing"
	"time"
)

func newTestAllowance(t *testing.T) *Allowance {
	t.Helper()
	return New()
}

type permissionStateProbe struct {
	*base.Base
	body      string
	found     bool
	failRead  bool
	failWrite bool
}

func (p *permissionStateProbe) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	req, ok := cparser.ParseAndValidate(ctx.Message())
	if !ok {
		return
	}
	result := "ok"
	switch req.Command {
	case "dev.sporeos.SPORE.state.retrieve":
		if p.failRead {
			result = "error code=Generic.Persistence what=failed"
		} else if !p.found {
			result = "ok empty"
		} else {
			result = "ok " + out.Pair("body", p.body).String()
		}
	case "dev.sporeos.SPORE.state.persist":
		if p.failWrite {
			result = "error code=Generic.Persistence what=failed"
		} else {
			p.body = req.Args["body"]
			p.found = true
		}
	default:
		result = "error code=Missing.Persistence what=unknown"
	}
	raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, result)
	ctx.Respond(message_event.Response(raw, "dev.sporeos.SPORE", req.Handle, ctx.Origin()))
}

type permissionPersistenceProbe struct {
	*base.Base
	messages chan string
}

func (p *permissionPersistenceProbe) OnMessage(ctx message_event.IMessageContext) {
	p.messages <- ctx.Message()
}

func sendPermissionChange(t *testing.T, a *Allowance, probe *permissionPersistenceProbe, operation, capability string) string {
	t.Helper()
	command := "dev.sporeos.SPORE.permission." + operation
	raw := fmt.Sprintf("%s ~h node=caller capability=%s", command, capability)
	a.OnRequest(message_event.Request(raw, "dev.sporeos.SPORE", command, "dev.sporeos.SPORE", "h"))
	select {
	case response := <-probe.messages:
		return response
	case <-time.After(3 * time.Second):
		t.Fatal("permission change did not respond")
		return ""
	}
}

func setupPersistenceTest(t *testing.T) (*Allowance, *permissionStateProbe, *permissionPersistenceProbe) {
	t.Helper()
	event.Init()
	state := &permissionStateProbe{Base: base.New(), body: "{}", found: true}
	event.Subscribe(state)
	a := newTestAllowance(t)
	a.Open()
	if !a.Load() {
		t.Fatal("could not load permissions")
	}
	probe := &permissionPersistenceProbe{Base: base.New(), messages: make(chan string, 1)}
	event.Subscribe(probe)
	t.Cleanup(func() {
		event.Unsubscribe(probe)
		a.Close()
		event.Unsubscribe(state)
	})
	return a, state, probe
}

func TestAllowancePersistsGrantAndRevoke(t *testing.T) {
	a, state, probe := setupPersistenceTest(t)
	a.tokens = append(a.tokens, makeGrant("caller", "temporary.call"))

	if response := sendPermissionChange(t, a, probe, "grant", "target.read"); !strings.Contains(response, " ok") {
		t.Fatalf("grant response = %q", response)
	}
	if strings.Contains(state.body, "temporary.call") {
		t.Fatalf("temporary token was persisted: %s", state.body)
	}

	restarted := newTestAllowance(t)
	if !restarted.Load() || !restarted.Can("caller", "target.read", "") || len(restarted.tokens) != 0 {
		t.Fatal("restart did not restore the grant without temporary tokens")
	}
	if response := sendPermissionChange(t, a, probe, "revoke", "target.read"); !strings.Contains(response, " ok") {
		t.Fatalf("revoke response = %q", response)
	}
	restarted = newTestAllowance(t)
	if !restarted.Load() || restarted.Can("caller", "target.read", "") {
		t.Fatal("revoked grant was restored after restart")
	}
}

func TestAllowanceLoadsMissingState(t *testing.T) {
	event.Init()
	state := &permissionStateProbe{Base: base.New()}
	event.Subscribe(state)
	t.Cleanup(func() { event.Unsubscribe(state) })
	a := newTestAllowance(t)
	if !a.Load() || a.Can("caller", "target.read", "") {
		t.Fatal("missing state did not initialize an empty grant set")
	}
}

func TestAllowanceRejectsInvalidOrUnavailableState(t *testing.T) {
	a, state, probe := setupPersistenceTest(t)
	for _, readFailure := range []bool{false, true} {
		state.body = "caller: [invalid\n"
		state.failRead = readFailure
		if a.Load() {
			t.Fatal("invalid or unavailable permissions were loaded")
		}
		if response := sendPermissionChange(t, a, probe, "grant", "target.read"); !strings.Contains(response, " error") {
			t.Fatalf("grant response = %q, want error", response)
		}
		if state.body != "caller: [invalid\n" || a.Can("caller", "target.read", "") {
			t.Fatal("failed load changed permissions")
		}
	}
}

func TestAllowanceRollsBackFailedSaves(t *testing.T) {
	a, state, probe := setupPersistenceTest(t)
	state.body = "caller:\n  - target.existing\n"
	if !a.Load() {
		t.Fatal("could not load existing grant")
	}
	state.failWrite = true

	if response := sendPermissionChange(t, a, probe, "grant", "target.new"); !strings.Contains(response, " error") {
		t.Fatalf("grant response = %q, want error", response)
	}
	if a.Can("caller", "target.new", "") {
		t.Fatal("failed grant was applied")
	}
	if response := sendPermissionChange(t, a, probe, "revoke", "target.existing"); !strings.Contains(response, " error") {
		t.Fatalf("revoke response = %q, want error", response)
	}
	if !a.Can("caller", "target.existing", "") {
		t.Fatal("failed revoke removed the existing grant")
	}
}

