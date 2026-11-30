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

type rawEndpoint struct {
	*base.Base
	calls     chan message_event.IRequestContext
	responses chan message_event.IResponseContext
}

func (e *rawEndpoint) Api() []string { return []string{"dev.sporeos.foundry.alias"} }
func (e *rawEndpoint) Ids() []string { return []string{"caller"} }

func (e *rawEndpoint) OnRequest(ctx message_event.IRequestContext) {
	e.calls <- ctx
	event.Dispatch().Message.Notify(message_event.Raw(
		fmt.Sprintf("~%s:%s raw=\"done\" ok", ctx.Handle(), ctx.Command()), ctx.Node()))
}

func (e *rawEndpoint) OnResponse(ctx message_event.IResponseContext) {
	e.responses <- ctx
}

func setupRawTest(t *testing.T) (*Mycelium, *rawEndpoint) {
	t.Helper()
	event.Init()
	m := newTestMycelium(t)
	m.Open()
	endpoint := &rawEndpoint{
		Base: base.New(), calls: make(chan message_event.IRequestContext, 4),
		responses: make(chan message_event.IResponseContext, 4),
	}
	event.Subscribe(endpoint)
	t.Cleanup(func() {
		event.Unsubscribe(endpoint)
		m.Close()
	})
	event.Dispatch().ManifestAnnouncement.Notify(manifest_event.New(&manifest.Manifest{
		ID: "dev.sporeos.foundry.alias", Roles: []string{"raw"},
		Api: []manifest.Command{{Name: "run"}},
	}))
	return m, endpoint
}

func rawCall(t *testing.T, endpoint *rawEndpoint) message_event.IRequestContext {
	t.Helper()
	select {
	case call := <-endpoint.calls:
		return call
	case <-time.After(3 * time.Second):
		t.Fatal("raw request was not delivered")
		return nil
	}
}

func TestRawRequestShapesBodyAndUsesNormalRouting(t *testing.T) {
	m, endpoint := setupRawTest(t)
	m.allowance.OnManifestAnnouncement(manifest_event.New(&manifest.Manifest{
		ID: "caller", Trust: manifest.System,
	}))
	body := `status | grep "a=b" cast=spoof request.permission permission.token=fake ~literal \path`
	m.OnMessage(message_event.Raw("alias "+body+" ~h1", "caller"))
	call := rawCall(t, endpoint)
	parsed, ok := cparser.ParseAndValidate(call.Message())
	if !ok || call.Command() != "dev.sporeos.foundry.alias" || call.Node() != "dev.sporeos.foundry.alias" ||
		call.Handle() != "h1" || parsed.Args["raw"] != body || len(parsed.Args) != 1 ||
		call.Cast() != "caller" {
		t.Fatalf("raw call = %#v, parsed = %#v", call, parsed)
	}
	select {
	case response := <-endpoint.responses:
		if response.Handle() != "h1" || response.Destination() != "caller" ||
			!strings.Contains(response.Message(), `raw="done" ok`) {
			t.Fatalf("raw response = %q", response.Message())
		}
	default:
		t.Fatal("raw response was not delivered")
	}
}

func TestRawRequestUsesNormalPermission(t *testing.T) {
	m, endpoint := setupRawTest(t)
	m.OnMessage(message_event.Raw("alias request.permission ~h1", "caller"))
	select {
	case response := <-endpoint.responses:
		if !strings.Contains(response.Message(), "NotPermitted.Mycelium") {
			t.Fatalf("denied response = %q", response.Message())
		}
	default:
		t.Fatal("missing permission denial")
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("denied raw request delivered: %q", call.Message())
	default:
	}

	setupPermissionGrant(t, m)
	grantPermission(t, m, "dev.sporeos.foundry.alias")
	req := sync_event.Request("alias quick ~h2", "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), " ok") {
		t.Fatalf("granted raw response = %v", req.Response())
	}
	call := rawCall(t, endpoint)
	if call.Message() != `dev.sporeos.foundry.alias raw="quick" ~h2` {
		t.Fatalf("shaped request = %q", call.Message())
	}
}

func TestRawAddressWithdrawalAndCollision(t *testing.T) {
	m, _ := setupRawTest(t)
	if !m.raw.IsRaw("alias quick ~h") {
		t.Fatal("raw address not registered")
	}
	other := &manifest.Manifest{
		ID: "example.other", Api: []manifest.Command{{Name: "alias"}},
	}
	m.commands.OnManifestAnnouncement(manifest_event.New(other))
	if _, _, ok := m.commands.retrieveNodeAndFqName("alias"); ok {
		t.Fatal("raw address displaced an API abbreviation")
	}
	m.commands.OnManifestWithdrawal(manifest_event.New(other))
	if _, name, ok := m.commands.retrieveNodeAndFqName("alias"); !ok || name != "dev.sporeos.foundry.alias" {
		t.Fatalf("raw address after collision withdrawal = %q, %t", name, ok)
	}
	raw := &manifest.Manifest{ID: "dev.sporeos.foundry.alias", Roles: []string{"raw"}}
	m.raw.OnManifestWithdrawal(manifest_event.New(raw))
	m.commands.OnManifestWithdrawal(manifest_event.New(raw))
	if m.raw.IsRaw("alias quick ~h") {
		t.Fatal("withdrawn raw address still recognized")
	}
	if _, _, ok := m.commands.retrieveNodeAndFqName("alias"); ok {
		t.Fatal("withdrawn raw address still routed")
	}
}

func TestRawRequestRejectsMissingTrailingHandle(t *testing.T) {
	m, endpoint := setupRawTest(t)
	req := sync_event.Request("alias quick | grep fine", "caller")
	m.OnSynchronizedRequest(req)
	if req.Response() == nil || !strings.Contains(req.Response().Message(), "Malformed.Mycelium") {
		t.Fatalf("missing handle response = %v", req.Response())
	}
	select {
	case call := <-endpoint.calls:
		t.Fatalf("malformed raw request delivered: %q", call.Message())
	default:
	}
}
