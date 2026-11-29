package mycelium

import (
	"fmt"
	"spored/internal/base"
	"spored/internal/cparser"
	"spored/internal/event"
	manifest_event "spored/internal/event/manifest"
	message_event "spored/internal/event/message"
	sync_event "spored/internal/event/sync"
	"spored/internal/manifest"
	"strings"
	"testing"
	"time"
)

func setupPermissionGrant(t *testing.T, m *Mycelium) {
	t.Helper()
	spore := &manifest.Manifest{
		ID: "dev.sporeos.SPORE", Trust: manifest.System,
		Api: []manifest.Command{{Name: "permission.grant"}},
	}
	m.commands.OnManifestAnnouncement(manifest_event.New(spore))
	m.allowance.OnManifestAnnouncement(manifest_event.New(spore))
}

func grantPermission(t *testing.T, m *Mycelium, capability string) {
	t.Helper()
	raw := fmt.Sprintf("dev.sporeos.SPORE.permission.grant ~grant node=caller capability=%s", capability)
	request := sync_event.Request(raw, "dev.sporeos.SPORE")
	m.OnSynchronizedRequest(request)
	response := request.Response()
	if response == nil || !strings.Contains(response.Message(), " ok") {
		t.Fatalf("grant response = %v", response)
	}
}

func TestSynchronizedRequestChecksOriginalCaller(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:%s ok", ctx.Handle(), ctx.Command())
	})
	m.allowance.OnManifestWithdrawal(manifest_event.New(&manifest.Manifest{
		ID: "caller", Trust: manifest.System,
	}))
	setupPermissionGrant(t, m)

	raw := "read request.permission ~sync"
	for _, cast := range []string{"SPORE.pipe:caller", "dev.sporeos.SPORE:caller"} {
		denied := sync_event.Request("read ~sync", cast)
		m.OnSynchronizedRequest(denied)
		if denied.Response() == nil || !strings.Contains(denied.Response().Message(), "NotPermitted.Mycelium") {
			t.Fatalf("denied response for %q = %v", cast, denied.Response())
		}
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("denied request was forwarded: %s", call.Command())
	default:
	}

	grantPermission(t, m, "source.read")
	allowed := sync_event.Request(raw, "SPORE.pipe:caller")
	m.OnSynchronizedRequest(allowed)
	if allowed.Response() == nil || !strings.Contains(allowed.Response().Message(), " ok") {
		t.Fatalf("allowed response = %v", allowed.Response())
	}
	call := pipeCall(t, endpoint)
	if call.Origin() != "caller" || call.Cast() != "SPORE.pipe:caller" {
		t.Fatalf("request identity = %q/%q", call.Cast(), call.Origin())
	}
	if strings.Contains(call.Message(), "request.permission") {
		t.Fatalf("hub flag was forwarded: %q", call.Message())
	}
}

func TestPipeChecksEachStage(t *testing.T) {
	m, endpoint := setupPipeTest(t, func(ctx message_event.IRequestContext) string {
		return fmt.Sprintf("~%s:%s ok", ctx.Handle(), ctx.Command())
	})
	m.allowance.OnManifestWithdrawal(manifest_event.New(&manifest.Manifest{
		ID: "caller", Trust: manifest.System,
	}))
	setupPermissionGrant(t, m)

	m.OnMessage(message_event.Raw("read ~h | write", "caller"))
	if response := pipeResult(t, endpoint); !strings.Contains(response.Message(), "NotPermitted.Mycelium") {
		t.Fatalf("first stage denial = %q", response.Message())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("denied first stage was forwarded: %s", call.Command())
	default:
	}

	grantPermission(t, m, "source.read")
	m.OnMessage(message_event.Raw("read ~h | write", "caller"))
	if response := pipeResult(t, endpoint); !strings.Contains(response.Message(), "NotPermitted.Mycelium") {
		t.Fatalf("second stage denial = %q", response.Message())
	}
	if call := pipeCall(t, endpoint); call.Command() != "source.read" || call.Origin() != "caller" {
		t.Fatalf("first stage = %q from %q", call.Command(), call.Origin())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("denied second stage was forwarded: %s", call.Command())
	default:
	}

	grantPermission(t, m, "target.write")
	m.OnMessage(message_event.Raw("read ~h | write", "caller"))
	if response := pipeResult(t, endpoint); !strings.Contains(response.Message(), " ok") {
		t.Fatalf("allowed pipe response = %q", response.Message())
	}
	first, second := pipeCall(t, endpoint), pipeCall(t, endpoint)
	if first.Command() != "source.read" || second.Command() != "target.write" {
		t.Fatalf("pipe stages = %q, %q", first.Command(), second.Command())
	}
}

type permissionFlowEndpoint struct {
	*base.Base
	calls     chan message_event.IRequestContext
	responses chan message_event.IResponseContext
}

func (p *permissionFlowEndpoint) Api() []string {
	return []string{"source.read", "target.write", "caller.io.confirm", "dev.sporeos.shell.io.confirm"}
}

func (p *permissionFlowEndpoint) Ids() []string { return []string{"caller"} }

func (p *permissionFlowEndpoint) OnRequest(ctx message_event.IRequestContext) {
	p.calls <- ctx
	flags := "ok"
	if ctx.Command() == "dev.sporeos.shell.io.confirm" || ctx.Command() == "caller.io.confirm" {
		flags = "ok yes"
	}
	raw := fmt.Sprintf("~%s:%s %s", ctx.Handle(), ctx.Command(), flags)
	event.Dispatch().Message.Notify(message_event.Raw(raw, ctx.Node()))
}

func (p *permissionFlowEndpoint) OnResponse(ctx message_event.IResponseContext) {
	p.responses <- ctx
}

func TestPermissionRequestWorksAcrossRoutes(t *testing.T) {
	for _, route := range []string{"synchronized", "asynchronous", "pipe", "direct"} {
		t.Run(route, func(t *testing.T) {
			event.Init()
			m := newTestMycelium(t)
			m.Open()
			endpoint := &permissionFlowEndpoint{
				Base: base.New(), calls: make(chan message_event.IRequestContext, 8),
				responses: make(chan message_event.IResponseContext, 1),
			}
			event.Subscribe(endpoint)
			defer event.Unsubscribe(endpoint)
			defer m.Close()

			manifests := []*manifest.Manifest{
				{ID: "source", Api: []manifest.Command{{Name: "read"}}},
				{ID: "target", Api: []manifest.Command{{Name: "write"}}},
				{ID: "caller", Roles: []string{"io"}, Api: []manifest.Command{{Name: "io.confirm"}}},
				{ID: "dev.sporeos.shell", Roles: []string{"io"}, Api: []manifest.Command{{Name: "io.confirm"}}},
				{ID: "dev.sporeos.SPORE", Trust: manifest.System, Api: []manifest.Command{{Name: "permission.request"}}},
			}
			for _, man := range manifests {
				event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
			}
			setupPermissionGrant(t, m)
			grantPermission(t, m, "dev.sporeos.shell.io.confirm")
			grantPermission(t, m, "caller.io.confirm")
			grantPermission(t, m, "dev.sporeos.SPORE.permission.request")

			var response message_event.IResponseContext
			if route == "pipe" {
				m.OnMessage(message_event.Raw("read request.permission ~h | write request.permission", "caller"))
				select {
				case response = <-endpoint.responses:
				case <-time.After(3 * time.Second):
					t.Fatal("pipe did not respond")
				}
			} else if route == "asynchronous" {
				m.OnMessage(message_event.Raw("read request.permission ~h", "caller"))
				select {
				case response = <-endpoint.responses:
				case <-time.After(3 * time.Second):
					t.Fatal("request did not respond")
				}
			} else if route == "direct" {
				request := sync_event.Request("dev.sporeos.SPORE.permission.request capability=source.read ~h", "caller")
				m.OnSynchronizedRequest(request)
				response = request.Response()
			} else {
				request := sync_event.Request("read request.permission ~h", "caller")
				m.OnSynchronizedRequest(request)
				response = request.Response()
			}
			if response == nil || !strings.Contains(response.Message(), " ok") {
				t.Fatalf("response = %v", response)
			}
			if route == "direct" && !strings.Contains(response.Message(), "permission.token=") {
				t.Fatalf("direct request did not return a token: %q", response.Message())
			}

			want := []string{"dev.sporeos.shell.io.confirm", "source.read"}
			if route == "direct" {
				want = []string{"dev.sporeos.shell.io.confirm"}
			} else if route == "pipe" {
				want = append(want, "dev.sporeos.shell.io.confirm", "target.write")
			}
			for _, command := range want {
				select {
				case call := <-endpoint.calls:
					if call.Command() != command {
						t.Fatalf("command = %q, want %q", call.Command(), command)
					}
					if command != "dev.sporeos.shell.io.confirm" {
						if call.Origin() != "caller" || strings.Contains(call.Message(), "request.permission") {
							t.Fatalf("forwarded request = %q from %q", call.Message(), call.Origin())
						}
					} else {
						parsed, ok := cparser.ParseAndValidate(call.Message())
						if !ok || !strings.Contains(parsed.Args["body"], "[caller]") {
							t.Fatalf("confirmation did not identify caller: %q", call.Message())
						}
					}

				default:
					t.Fatalf("missing call to %s", command)
				}
			}

		})
	}
}

func TestPermissionRequestDoesNotFallBackWithoutShell(t *testing.T) {
	event.Init()
	m := newTestMycelium(t)
	m.Open()
	t.Cleanup(m.Close)
	endpoint := &permissionFlowEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 1),
		responses: make(chan message_event.IResponseContext, 1),
	}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	for _, man := range []*manifest.Manifest{
		{ID: "source", Api: []manifest.Command{{Name: "read"}}},
		{ID: "caller", Roles: []string{"io"}, Api: []manifest.Command{{Name: "io.confirm"}}},
		{ID: "dev.sporeos.SPORE", Trust: manifest.System, Api: []manifest.Command{{Name: "permission.request"}}},
	} {
		event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	}
	setupPermissionGrant(t, m)
	grantPermission(t, m, "caller.io.confirm")
	grantPermission(t, m, "dev.sporeos.SPORE.permission.request")

	req := sync_event.Request("read request.permission ~h", "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), "NotPermitted.Mycelium") {
		t.Fatalf("response = %v, want permission denial", req.Response())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("permission request fell back to %s", call.Command())
	default:
	}
}

func TestPermissionRequestRequiresConfirmationPermission(t *testing.T) {
	event.Init()
	m := newTestMycelium(t)
	m.Open()
	t.Cleanup(m.Close)
	endpoint := &permissionFlowEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 1),
		responses: make(chan message_event.IResponseContext, 1),
	}
	event.Subscribe(endpoint)
	t.Cleanup(func() { event.Unsubscribe(endpoint) })

	for _, man := range []*manifest.Manifest{
		{ID: "source", Api: []manifest.Command{{Name: "read"}}},
		{ID: "dev.sporeos.shell", Roles: []string{"io"}, Api: []manifest.Command{{Name: "io.confirm"}}},
		{ID: "dev.sporeos.SPORE", Trust: manifest.System, Api: []manifest.Command{{Name: "permission.request"}}},
	} {
		event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
	}
	setupPermissionGrant(t, m)
	grantPermission(t, m, "dev.sporeos.SPORE.permission.request")

	req := sync_event.Request("read request.permission ~h", "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), "NotPermitted.Mycelium") {
		t.Fatalf("response = %v, want permission denial", req.Response())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("unauthorized confirmation was sent: %s", call.Command())
	default:
	}
}

func TestPermissionRequestRequiresPermissionForAPI(t *testing.T) {
	for _, raw := range []string{
		"read request.permission ~h",
		"dev.sporeos.SPORE.permission.request capability=source.read ~h",
	} {
		t.Run(raw, func(t *testing.T) {
			event.Init()
			m := newTestMycelium(t)
			m.Open()
			t.Cleanup(m.Close)
			endpoint := &permissionFlowEndpoint{
				Base: base.New(), calls: make(chan message_event.IRequestContext, 1),
				responses: make(chan message_event.IResponseContext, 1),
			}
			event.Subscribe(endpoint)
			t.Cleanup(func() { event.Unsubscribe(endpoint) })

			for _, man := range []*manifest.Manifest{
				{ID: "source", Api: []manifest.Command{{Name: "read"}}},
				{ID: "dev.sporeos.shell", Roles: []string{"io"}, Api: []manifest.Command{{Name: "io.confirm"}}},
				{ID: "dev.sporeos.SPORE", Trust: manifest.System, Api: []manifest.Command{{Name: "permission.request"}}},
			} {
				event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(man))
			}
			setupPermissionGrant(t, m)
			grantPermission(t, m, "dev.sporeos.shell.io.confirm")

			req := sync_event.Request(raw, "caller")
			m.OnSynchronizedRequest(req)
			if req.Response() == nil || !strings.Contains(req.Response().Message(), "NotPermitted.Mycelium") {
				t.Fatalf("response = %v, want permission denial", req.Response())
			}
			select {
			case call := <-endpoint.calls:
				t.Fatalf("unauthorized request was forwarded: %s", call.Command())
			default:
			}
		})
	}
}
