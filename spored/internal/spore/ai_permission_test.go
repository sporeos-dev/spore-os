// Copyright 2026 Matt Harrison
// SPDX-License-Identifier: AGPL-3.0-only

package spore

import (
	"fmt"
	"slices"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"testing"
)

type permissionCallProbe struct {
	*base.Base
	handle func(sync_event.ISynchronizedRequestContext)
}

func (p *permissionCallProbe) OnSynchronizedRequest(ctx sync_event.ISynchronizedRequestContext) {
	p.handle(ctx)
}

func TestIoConfirmPreservesActorAndRequester(t *testing.T) {
	event.Init()
	probe := &permissionCallProbe{
		Base: base.New().SetName("io-confirm-test"),
		handle: func(ctx sync_event.ISynchronizedRequestContext) {
			if ctx.Origin() != "dev.sporeos.SPORE:example.caller" {
				t.Errorf("origin = %q", ctx.Origin())
			}
			req, ok := cparser.ParseAndValidate(ctx.Message())
			if !ok || req.Command != "io.confirm" {
				t.Fatalf("unexpected request: %q", ctx.Message())
			}
			raw := fmt.Sprintf("~%s:%s ok yes", req.Handle, req.Command)
			ctx.Respond(message_event.Response(raw, "example.caller", req.Handle, "dev.sporeos.SPORE"))
		},
	}
	event.Subscribe(probe)
	t.Cleanup(func() { event.Unsubscribe(probe) })

	confirmed, ok := IoConfirm("example.caller", "Continue?", nil)
	if !ok || !confirmed {
		t.Fatalf("confirmation = %v, success = %v", confirmed, ok)
	}
}

func TestPermissionCalls(t *testing.T) {
	const node = `example.node "quoted"`
	const capability = `example.cap\path`

	for _, call := range []struct {
		name string
		fn   func(string, string, bool) bool
	}{
		{"grant", GrantPermission},
		{"revoke", RevokePermission},
	} {
		for _, scenario := range []struct {
			name     string
			soft     bool
			response string
			want     bool
		}{
			{"success", false, "ok", true},
			{"soft success", true, "ok", true},
			{"error", true, `error code=Generic.Permission what="failed"`, false},
			{"cancelled", false, "ok cancelled", false},
			{"malformed", false, "", false},
			{"missing response", false, "missing", false},
		} {
			t.Run(call.name+"/"+scenario.name, func(t *testing.T) {
				event.Init()
				probe := &permissionCallProbe{
					Base: base.New().SetName("permission-call-test"),
					handle: func(ctx sync_event.ISynchronizedRequestContext) {
						if ctx.Origin() != "dev.sporeos.SPORE" {
							t.Errorf("origin = %q", ctx.Origin())
						}
						req, ok := cparser.ParseAndValidate(ctx.Message())
						if !ok {
							t.Fatalf("invalid request: %q", ctx.Message())
						}
						if req.Type != cparser.TypeRequest || req.Command != "dev.sporeos.SPORE.permission."+call.name ||
							req.Handle == "" || req.Args["node"] != node || req.Args["capability"] != capability ||
							slices.Contains(req.Flags, "soft") != scenario.soft {
							t.Fatalf("unexpected request: %+v", req)
						}
						if scenario.response != "missing" {
							raw := fmt.Sprintf("~%s:%s %s", req.Handle, req.Command, scenario.response)
							ctx.Respond(message_event.Response(raw, "dev.sporeos.SPORE", req.Handle, ctx.Origin()))
						}
					},
				}
				event.Subscribe(probe)
				t.Cleanup(func() { event.Unsubscribe(probe) })

				if got := call.fn(node, capability, scenario.soft); got != scenario.want {
					t.Fatalf("success = %v, want %v", got, scenario.want)
				}
			})
		}
	}
}
